// Package library keeps the school's books, their copies and who has them.
package library

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sandilya27/sms/api/internal/db/sqlc"
	"github.com/sandilya27/sms/api/internal/httpapi"
	"github.com/sandilya27/sms/api/internal/people"
)

type BookInput struct {
	Title    string `json:"title" minLength:"1" maxLength:"200" pattern:"\\S" patternDescription:"a title"`
	Author   string `json:"author" maxLength:"200"`
	ISBN     string `json:"isbn" maxLength:"20"`
	Category string `json:"category" maxLength:"60"`
	Shelf    string `json:"shelf" maxLength:"30"`
}
type BookRow struct {
	ID        uuid.UUID `json:"id"`
	Title     string    `json:"title"`
	Author    string    `json:"author"`
	Category  string    `json:"category"`
	Shelf     string    `json:"shelf"`
	Copies    int64     `json:"copies" doc:"Not counting lost and withdrawn ones"`
	Available int64     `json:"available"`
}
type BookPage struct {
	Total      int64     `json:"total"`
	Books      []BookRow `json:"books" nullable:"false"`
	Categories []string  `json:"categories" nullable:"false"`
}
type Copy struct {
	ID       uuid.UUID `json:"id"`
	Number   string    `json:"number"`
	State    string    `json:"state" enum:"in_use,lost,withdrawn"`
	Lent     bool      `json:"lent"`
	DueOn    string    `json:"dueOn"`
	Borrower string    `json:"borrower" doc:"Only for the people who run the library"`
}
type Book struct {
	ID uuid.UUID `json:"id"`
	BookInput
	Copies []Copy `json:"copies" nullable:"false"`
}
type NewCopies struct {
	Count   int      `json:"count" minimum:"0" maximum:"50" doc:"How many to number automatically. Ignored when numbers are given"`
	Numbers []string `json:"numbers" nullable:"false" maxItems:"50" doc:"Accession numbers the copies already have"`
}
type Loan struct {
	ID         uuid.UUID  `json:"id"`
	BookID     uuid.UUID  `json:"bookId"`
	Title      string     `json:"title"`
	Number     string     `json:"number"`
	Borrower   string     `json:"borrower"`
	StudentID  *uuid.UUID `json:"studentId"`
	EmployeeID *uuid.UUID `json:"employeeId"`
	Section    string     `json:"section"`
	LentOn     string     `json:"lentOn"`
	DueOn      string     `json:"dueOn"`
	ReturnedOn string     `json:"returnedOn"`
	Lost       bool       `json:"lost"`
}
type LoanPage struct {
	Total int64  `json:"total"`
	Loans []Loan `json:"loans" nullable:"false"`
}
type Borrower struct {
	ID      uuid.UUID `json:"id"`
	Name    string    `json:"name"`
	Kind    string    `json:"kind" enum:"student,employee"`
	Number  string    `json:"number"`
	Detail  string    `json:"detail" doc:"A student's class, or a job title"`
	Holding int64     `json:"holding" doc:"Books they have now"`
}
type LibraryRules struct {
	Days int32 `json:"days" minimum:"1" maximum:"180" doc:"How long a loan lasts"`
	Max  int32 `json:"max" minimum:"1" maximum:"50" doc:"Books a student may have at once"`
}
type Lent struct {
	Title    string `json:"title"`
	Borrower string `json:"borrower"`
	DueOn    string `json:"dueOn"`
}
type Returned struct {
	Title    string `json:"title"`
	Borrower string `json:"borrower"`
	DaysLate int32  `json:"daysLate"`
}

func (b *BookInput) tidy() {
	for _, v := range []*string{&b.Title, &b.Author, &b.Category, &b.Shelf} {
		*v = strings.Join(strings.Fields(*v), " ")
	}
	b.ISBN = strings.NewReplacer("-", "", " ", "").Replace(b.ISBN)
}

// AddCopies gives copies the typed numbers, or the next free ones.
func AddCopies(ctx context.Context, q *sqlc.Queries, school, book uuid.UUID, in NewCopies) error {
	add := func(number string) (bool, error) {
		n, err := q.AddCopy(ctx, sqlc.AddCopyParams{SchoolID: school, BookID: book, Number: number})
		return n > 0, err
	}
	for _, typed := range in.Numbers {
		number := strings.TrimSpace(typed)
		if number == "" || len(number) > 20 {
			return httpapi.Invalid(map[string]string{"numbers": "must each be 1 to 20 characters"})
		}
		if ok, err := add(number); err != nil {
			return err
		} else if !ok {
			return huma.Error409Conflict("Number " + number + " is already used. Each copy needs its own.")
		}
	}
	for made := 0; len(in.Numbers) == 0 && made < in.Count; {
		n, err := q.TakeNumbers(ctx, sqlc.TakeNumbersParams{SchoolID: school, Name: "book", N: 1})
		if err != nil {
			return err
		}
		ok, err := add(fmt.Sprintf("LIB-%05d", n)) // someone may have typed this one already
		if err != nil {
			return err
		}
		if ok {
			made++
		}
	}
	return nil
}

func after(days int32) string {
	return time.Now().In(people.India).AddDate(0, 0, int(days)).Format(time.DateOnly)
}

func Routes(r httpapi.Router) {
	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/books", Permission: "library:read", Summary: "Find books by title, author, ISBN or accession number"},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			Search   string `query:"search" maxLength:"100"`
			Category string `query:"category" maxLength:"60"`
			Page     int32  `query:"page" default:"1" minimum:"1" maximum:"10000"`
		}) (*httpapi.One[BookPage], error) {
			q := sqlc.New(req.Tx)
			rows, err := q.ListBooks(ctx, sqlc.ListBooksParams{Search: strings.TrimSpace(in.Search), Category: in.Category, Skip: (in.Page - 1) * 50})
			if err != nil {
				return nil, err
			}
			out := BookPage{Books: []BookRow{}, Categories: []string{}}
			for _, b := range rows {
				out.Total = b.Total
				out.Books = append(out.Books, BookRow{b.ID, b.Title, b.Author, b.Category, b.Shelf, b.Copies, b.Available})
			}
			categories, err := q.ListBookCategories(ctx)
			out.Categories = append(out.Categories, categories...)
			return &httpapi.One[BookPage]{Body: out}, err
		})

	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/books", Permission: "library:manage", Summary: "Add a book with its copies", Status: 201},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			Body struct {
				BookInput
				NewCopies
			}
		}) (*httpapi.One[people.Created], error) {
			q, b := sqlc.New(req.Tx), &in.Body.BookInput
			b.tidy()
			id, err := q.CreateBook(ctx, sqlc.CreateBookParams{SchoolID: req.School, Title: b.Title, Author: b.Author, Isbn: b.ISBN, Category: b.Category, Shelf: b.Shelf})
			if err == nil {
				err = AddCopies(ctx, q, req.School, id, in.Body.NewCopies)
			}
			return &httpapi.One[people.Created]{Body: people.Created{ID: id}}, err
		})

	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/books/{id}", Permission: "library:read", Summary: "One book and its copies"},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.One[Book], error) {
			q := sqlc.New(req.Tx)
			b, err := q.GetBook(ctx, in.ID)
			if err != nil {
				return nil, err
			}
			out := Book{ID: b.ID, BookInput: BookInput{b.Title, b.Author, b.Isbn, b.Category, b.Shelf}, Copies: []Copy{}}
			copies, err := q.ListCopies(ctx, sqlc.ListCopiesParams{BookID: in.ID, Scope: int32(req.Scope)})
			for _, c := range copies {
				out.Copies = append(out.Copies, Copy(c))
			}
			return &httpapi.One[Book]{Body: out}, err
		})

	httpapi.Route(r, httpapi.Op{Method: "PUT", Path: "/books/{id}", Permission: "library:manage", Summary: "Change a book's details", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			httpapi.ByID
			Body BookInput
		}) (*httpapi.None, error) {
			b := &in.Body
			b.tidy()
			return httpapi.Changed(sqlc.New(req.Tx).UpdateBook(ctx, sqlc.UpdateBookParams{ID: in.ID, Title: b.Title, Author: b.Author, Isbn: b.ISBN, Category: b.Category, Shelf: b.Shelf}))
		})

	httpapi.Route(r, httpapi.Op{Method: "DELETE", Path: "/books/{id}", Permission: "library:manage", Summary: "Remove a book that was never lent", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.None, error) {
			return httpapi.Changed(sqlc.New(req.Tx).DeleteBook(ctx, in.ID))
		})

	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/books/{id}/copies", Permission: "library:manage", Summary: "Add copies of a book", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			httpapi.ByID
			Body NewCopies
		}) (*httpapi.None, error) {
			return nil, AddCopies(ctx, sqlc.New(req.Tx), req.School, in.ID, in.Body)
		})

	httpapi.Route(r, httpapi.Op{Method: "PUT", Path: "/book-copies/{id}", Permission: "library:manage", Summary: "Mark a copy as lost, withdrawn or back in use. Losing a lent copy ends its loan", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			httpapi.ByID
			Body struct {
				State string `json:"state" enum:"in_use,lost,withdrawn"`
			}
		}) (*httpapi.None, error) {
			q := sqlc.New(req.Tx)
			if _, err := q.LockCopy(ctx, in.ID); err != nil {
				return nil, err
			}
			loan, err := q.CopyLoan(ctx, sqlc.CopyLoanParams{CopyID: in.ID, Today: people.Today()})
			if err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return nil, err
			}
			if err == nil {
				switch in.Body.State {
				case "withdrawn":
					return nil, huma.Error409Conflict(loan.Borrower + " has this copy. Take it back first.")
				case "lost":
					if err := q.EndLoan(ctx, sqlc.EndLoanParams{ID: loan.ID, Lost: true, Today: people.Today()}); err != nil {
						return nil, err
					}
				}
			}
			return nil, q.SetCopyState(ctx, sqlc.SetCopyStateParams{ID: in.ID, State: in.Body.State})
		})

	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/library/rules", Permission: "library:read", Summary: "How long and how many"},
		func(ctx context.Context, req *httpapi.Request, _ *struct{}) (*httpapi.One[LibraryRules], error) {
			rules, err := sqlc.New(req.Tx).LibraryRules(ctx)
			return &httpapi.One[LibraryRules]{Body: LibraryRules(rules)}, err
		})
	httpapi.Route(r, httpapi.Op{Method: "PUT", Path: "/library/rules", Permission: "library:manage", Summary: "Change how long and how many. Books already lent keep their date", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.One[LibraryRules]) (*httpapi.None, error) {
			return nil, sqlc.New(req.Tx).SetLibraryRules(ctx, sqlc.SetLibraryRulesParams{LibraryDays: in.Body.Days, LibraryLimit: in.Body.Max})
		})

	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/library/borrowers", Permission: "library:manage", Summary: "Find a student or staff member to lend to"},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			Search string `query:"search" required:"true" minLength:"2" maxLength:"100"`
		}) (*httpapi.List[Borrower], error) {
			rows, err := sqlc.New(req.Tx).FindBorrowers(ctx, strings.TrimSpace(in.Search))
			out := []Borrower{}
			for _, b := range rows {
				out = append(out, Borrower(b))
			}
			return &httpapi.List[Borrower]{Body: out}, err
		})

	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/loans", Permission: "library:read", Summary: "Books lent. Families and staff see their own"},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			Show      string `query:"show" enum:"all,out,overdue,returned" default:"out"`
			Search    string `query:"search" maxLength:"100"`
			StudentID string `query:"studentId" format:"uuid"`
			Page      int32  `query:"page" default:"1" minimum:"1" maximum:"10000"`
		}) (*httpapi.One[LoanPage], error) {
			p := sqlc.ListLoansParams{Scope: int32(req.Scope), Show: in.Show, Today: people.Today(), Search: strings.TrimSpace(in.Search), Skip: (in.Page - 1) * 50}
			if in.StudentID != "" {
				id, err := uuid.Parse(in.StudentID)
				if err != nil {
					return nil, pgx.ErrNoRows
				}
				p.StudentID = &id
			}
			rows, err := sqlc.New(req.Tx).ListLoans(ctx, p)
			out := LoanPage{Loans: []Loan{}}
			for _, l := range rows {
				out.Total = l.Total
				out.Loans = append(out.Loans, Loan{l.ID, l.BookID, l.Title, l.Number, l.Borrower, l.StudentID, l.EmployeeID, l.Section, l.LentOn, l.DueOn, l.ReturnedOn, l.Lost})
			}
			return &httpapi.One[LoanPage]{Body: out}, err
		})

	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/loans", Permission: "library:manage", Summary: "Lend a copy", Status: 201},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			Body struct {
				Number     string     `json:"number" minLength:"1" maxLength:"20" doc:"The copy's accession number"`
				StudentID  *uuid.UUID `json:"studentId,omitempty"`
				EmployeeID *uuid.UUID `json:"employeeId,omitempty"`
			}
		}) (*httpapi.One[Lent], error) {
			b, q := in.Body, sqlc.New(req.Tx)
			if (b.StudentID == nil) == (b.EmployeeID == nil) {
				return nil, huma.Error422UnprocessableEntity("Choose who is borrowing the book.")
			}
			rules, err := q.LibraryRules(ctx)
			if err != nil {
				return nil, err
			}
			out := Lent{DueOn: after(rules.Days)}
			if b.StudentID != nil {
				// Held until the loan is saved, so two desks can't both lend the last book allowed.
				s, err := q.LockActiveStudent(ctx, *b.StudentID)
				if errors.Is(err, pgx.ErrNoRows) {
					return nil, huma.Error409Conflict("That student has left the school.")
				}
				if err != nil {
					return nil, err
				}
				out.Borrower = s.Name
				if n, err := q.CountLoans(ctx, b.StudentID); err != nil {
					return nil, err
				} else if n >= int64(rules.Max) {
					return nil, huma.Error409Conflict(fmt.Sprintf("%s already has %d of the %d books allowed. Take one back first.", s.Name, n, rules.Max))
				}
			} else if out.Borrower, err = q.LockEmployee(ctx, *b.EmployeeID); errors.Is(err, pgx.ErrNoRows) {
				return nil, huma.Error409Conflict("That person has left the school.")
			} else if err != nil {
				return nil, err
			}
			k, err := findCopy(ctx, q, b.Number)
			if err != nil {
				return nil, err
			}
			if k.State != "in_use" {
				return nil, huma.Error409Conflict("Copy " + k.Number + " is marked as " + k.State + ". Put it back in use on the book's page first.")
			}
			out.Title = k.Title
			_, err = q.Lend(ctx, sqlc.LendParams{SchoolID: req.School, CopyID: k.ID, StudentID: b.StudentID, EmployeeID: b.EmployeeID, LentOn: people.Today(), DueOn: out.DueOn})
			return &httpapi.One[Lent]{Body: out}, err
		})

	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/loans/return", Permission: "library:manage", Summary: "Take a copy back"},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			Body struct {
				Number string `json:"number" minLength:"1" maxLength:"20" doc:"The copy's accession number"`
			}
		}) (*httpapi.One[Returned], error) {
			q := sqlc.New(req.Tx)
			k, err := findCopy(ctx, q, in.Body.Number)
			if err != nil {
				return nil, err
			}
			loan, err := q.CopyLoan(ctx, sqlc.CopyLoanParams{CopyID: k.ID, Today: people.Today()})
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, huma.Error409Conflict("Copy " + k.Number + " of " + k.Title + " isn't lent to anyone.")
			}
			if err != nil {
				return nil, err
			}
			return &httpapi.One[Returned]{Body: Returned{k.Title, loan.Borrower, loan.DaysLate}}, q.EndLoan(ctx, sqlc.EndLoanParams{ID: loan.ID, Today: people.Today()})
		})

	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/loans/{id}/renew", Permission: "library:manage", Summary: "Give someone longer, counted from today", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.None, error) {
			q := sqlc.New(req.Tx)
			rules, err := q.LibraryRules(ctx)
			if err != nil {
				return nil, err
			}
			return httpapi.Changed(q.RenewLoan(ctx, sqlc.RenewLoanParams{ID: in.ID, DueOn: after(rules.Days)}))
		})
}

// findCopy holds the copy, so it can't be lent, returned or withdrawn twice at once.
func findCopy(ctx context.Context, q *sqlc.Queries, number string) (sqlc.LockCopyByNumberRow, error) {
	number = strings.TrimSpace(number)
	k, err := q.LockCopyByNumber(ctx, number)
	if errors.Is(err, pgx.ErrNoRows) {
		err = httpapi.Invalid(map[string]string{"number": "isn't in the library"})
	}
	return k, err
}
