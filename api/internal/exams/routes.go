// Package exams runs exams from the timetable to the report card.
package exams

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sandilya27/sms/api/internal/access"
	"github.com/sandilya27/sms/api/internal/db/sqlc"
	"github.com/sandilya27/sms/api/internal/httpapi"
	"github.com/sandilya27/sms/api/internal/people"
)

type ExamRow struct {
	ID          uuid.UUID  `json:"id"`
	Name        string     `json:"name"`
	PublishedAt *time.Time `json:"publishedAt"`
	Papers      int64      `json:"papers"`
	StartsOn    string     `json:"startsOn" doc:"Empty until a paper has a date"`
	EndsOn      string     `json:"endsOn"`
}
type Paper struct {
	ID          uuid.UUID `json:"id"`
	ClassID     uuid.UUID `json:"classId"`
	SubjectID   uuid.UUID `json:"subjectId"`
	Subject     string    `json:"subject"`
	MaxMarks    int32     `json:"maxMarks"`
	InternalMax int32     `json:"internalMax"`
	Date        string    `json:"date"`
	StartsAt    string    `json:"startsAt"`
	EndsAt      string    `json:"endsAt"`
}
type PaperInput struct {
	SubjectID   uuid.UUID `json:"subjectId"`
	MaxMarks    int32     `json:"maxMarks" minimum:"1" maximum:"1000"`
	InternalMax int32     `json:"internalMax" minimum:"0" maximum:"1000" doc:"0 when there is no internal assessment"`
	Date        string    `json:"date" pattern:"^(\\d{4}-\\d\\d-\\d\\d)?$" patternDescription:"a date, or empty for work with no sitting"`
	StartsAt    string    `json:"startsAt" pattern:"^(([01]\\d|2[0-3]):[0-5]\\d)?$" patternDescription:"a time such as 09:30"`
	EndsAt      string    `json:"endsAt" pattern:"^(([01]\\d|2[0-3]):[0-5]\\d)?$" patternDescription:"a time such as 12:30"`
}
type MarkSheetRow struct {
	SectionID uuid.UUID `json:"sectionId"`
	Section   string    `json:"section"`
	PaperID   uuid.UUID `json:"paperId"`
	Subject   string    `json:"subject"`
	Students  int64     `json:"students"`
	Done      int64     `json:"done"`
	Yours     bool      `json:"yours" doc:"Whether the caller may enter these marks"`
}
type Exam struct {
	ID          uuid.UUID      `json:"id"`
	Name        string         `json:"name"`
	YearID      uuid.UUID      `json:"yearId"`
	Year        string         `json:"year"`
	YearStarts  string         `json:"yearStarts"`
	YearEnds    string         `json:"yearEnds"`
	PublishedAt *time.Time     `json:"publishedAt"`
	Papers      []Paper        `json:"papers" nullable:"false"`
	Sheets      []MarkSheetRow `json:"sheets" nullable:"false"`
}
type MarkedStudent struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	AdmissionNo string    `json:"admissionNo"`
	Absent      bool      `json:"absent"`
	Score       *float64  `json:"score"`
	Internal    *float64  `json:"internal"`
}
type MarkSheet struct {
	Exam        string          `json:"exam"`
	Section     string          `json:"section"`
	Subject     string          `json:"subject"`
	MaxMarks    int32           `json:"maxMarks"`
	InternalMax int32           `json:"internalMax"`
	Published   bool            `json:"published"`
	Students    []MarkedStudent `json:"students" nullable:"false"`
}
type MarkInput struct {
	ID       uuid.UUID `json:"id" doc:"The student"`
	Absent   bool      `json:"absent"`
	Score    *float64  `json:"score" minimum:"0" maximum:"1000" multipleOf:"0.5"`
	Internal *float64  `json:"internal" minimum:"0" maximum:"1000" multipleOf:"0.5"`
}
type ResultStudent struct {
	ID          uuid.UUID  `json:"id"`
	Name        string     `json:"name"`
	AdmissionNo string     `json:"admissionNo"`
	CardID      *uuid.UUID `json:"cardId" doc:"Set once published"`
	Result
	Remark string `json:"remark"`
}
type ResultSheet struct {
	Exam      string          `json:"exam"`
	Year      string          `json:"year"`
	Section   string          `json:"section"`
	Published bool            `json:"published"`
	Yours     bool            `json:"yours" doc:"Whether the caller may write remarks here"`
	Students  []ResultStudent `json:"students" nullable:"false"`
}
type StudentCard struct {
	ID          uuid.UUID  `json:"id"`
	Exam        string     `json:"exam"`
	Year        string     `json:"year"`
	PublishedAt *time.Time `json:"publishedAt"`
	Percent     float64    `json:"percent"`
	Grade       string     `json:"grade"`
	Passed      bool       `json:"passed"`
}
type StudentPaper struct {
	Exam     string `json:"exam"`
	Subject  string `json:"subject"`
	Date     string `json:"date"`
	StartsAt string `json:"startsAt"`
	EndsAt   string `json:"endsAt"`
	MaxMarks int32  `json:"maxMarks"`
}
type StudentResults struct {
	Student  string         `json:"student"`
	Cards    []StudentCard  `json:"cards" nullable:"false"`
	Upcoming []StudentPaper `json:"upcoming" nullable:"false"`
}
type ReportCard struct {
	ID        uuid.UUID `json:"id"`
	StudentID uuid.UUID `json:"studentId"`
	Card
}

// Exported because Huma ignores embedded types it can't see.
type SectionOfExam struct {
	ID        uuid.UUID `path:"id"`
	SectionID uuid.UUID `path:"sectionId"`
}
type SheetOfPaper struct {
	ID        uuid.UUID `path:"id"`
	SectionID uuid.UUID `path:"sectionId"`
}

type pdfFile struct {
	ContentType  string `header:"Content-Type"`
	Disposition  string `header:"Content-Disposition"`
	CacheControl string `header:"Cache-Control"`
	Body         []byte
}

func servePDF(ctx context.Context, q *sqlc.Queries, school uuid.UUID, name string, rows []json.RawMessage) (*pdfFile, error) {
	look, err := q.ReportLook(ctx, school)
	if err != nil {
		return nil, err
	}
	cards := make([]Card, len(rows))
	for i, r := range rows {
		if err := json.Unmarshal(r, &cards[i]); err != nil {
			return nil, err
		}
	}
	body, err := drawCards(cards, look.Colours, look.Logo)
	return &pdfFile{"application/pdf", `inline; filename="` + name + `.pdf"`, "private, no-store", body}, err
}

var errClosed = huma.Error409Conflict("These results are published. A school leader can reopen the exam to correct them.")

// checkPapers returns what is wrong with a class's papers, by field.
func checkPapers(papers []PaperInput, yearStarts, yearEnds string) map[string]string {
	bad := map[string]string{}
	for i, p := range papers {
		field := func(name string) string { return fmt.Sprintf("papers[%d].%s", i, name) }
		if (p.Date == "") != (p.StartsAt == "") || (p.Date == "") != (p.EndsAt == "") {
			bad[field("date")] = "needs a start and end time, or leave all three empty"
			continue
		}
		if p.Date == "" {
			continue
		}
		if _, err := time.Parse(time.DateOnly, p.Date); err != nil {
			bad[field("date")] = "is not a real date"
		} else if p.Date < yearStarts || p.Date > yearEnds {
			bad[field("date")] = "is outside the academic year"
		}
		if p.EndsAt <= p.StartsAt {
			bad[field("endsAt")] = "must be after the start"
		}
		for j, other := range papers[:i] {
			if other.SubjectID == p.SubjectID {
				bad[field("subjectId")] = "is listed twice"
			}
			if other.Date == p.Date && other.StartsAt < p.EndsAt && p.StartsAt < other.EndsAt {
				bad[field("date")] = fmt.Sprintf("overlaps paper %d for this class", j+1)
			}
		}
	}
	return bad
}

func Routes(r httpapi.Router) {
	scaleRoutes(r)
	examRoutes(r)
	markRoutes(r)
	cardRoutes(r)
}

func examRoutes(r httpapi.Router) {
	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/academic-years/{id}/exams", Permission: "exams:read", Summary: "List a year's exams"},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.List[ExamRow], error) {
			rows, err := sqlc.New(req.Tx).ListExams(ctx, in.ID)
			out := []ExamRow{}
			for _, e := range rows {
				out = append(out, ExamRow(e))
			}
			return &httpapi.List[ExamRow]{Body: out}, err
		})

	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/exams/{id}", Permission: "exams:read", Summary: "An exam, its papers and how far marking has got"},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.One[Exam], error) {
			q := sqlc.New(req.Tx)
			e, err := q.GetExam(ctx, in.ID)
			if err != nil {
				return nil, err
			}
			out := Exam{ID: e.ID, Name: e.Name, YearID: e.YearID, Year: e.Year, YearStarts: e.YearStarts, YearEnds: e.YearEnds, PublishedAt: e.PublishedAt,
				Papers: []Paper{}, Sheets: []MarkSheetRow{}}
			papers, err := q.ListPapers(ctx, in.ID)
			if err != nil {
				return nil, err
			}
			for _, p := range papers {
				out.Papers = append(out.Papers, Paper(p))
			}
			sheets, err := q.ListMarkSheets(ctx, sqlc.ListMarkSheetsParams{ID: in.ID, Scope: int32(req.Scope)})
			for _, s := range sheets {
				out.Sheets = append(out.Sheets, MarkSheetRow(s))
			}
			return &httpapi.One[Exam]{Body: out}, err
		})

	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/exams", Permission: "exams:manage", Summary: "Add an exam, with another exam's papers if wanted", Status: 201},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			Body struct {
				YearID   uuid.UUID  `json:"yearId"`
				Name     string     `json:"name" minLength:"1" maxLength:"60"`
				CopyFrom *uuid.UUID `json:"copyFrom,omitempty" doc:"Copies its subjects and marks, not its dates"`
			}
		}) (*httpapi.One[people.Created], error) {
			name := strings.TrimSpace(in.Body.Name)
			if name == "" {
				return nil, httpapi.Invalid(map[string]string{"name": "is needed"})
			}
			q := sqlc.New(req.Tx)
			id, err := q.CreateExam(ctx, sqlc.CreateExamParams{SchoolID: req.School, YearID: in.Body.YearID, Name: name})
			if err == nil && in.Body.CopyFrom != nil {
				err = q.CopyPapers(ctx, sqlc.CopyPapersParams{FromExam: *in.Body.CopyFrom, ToExam: id})
			}
			return &httpapi.One[people.Created]{Body: people.Created{ID: id}}, err
		})

	httpapi.Route(r, httpapi.Op{Method: "PUT", Path: "/exams/{id}", Permission: "exams:manage", Summary: "Rename an exam", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			httpapi.ByID
			Body struct {
				Name string `json:"name" minLength:"1" maxLength:"60" pattern:"\\S" patternDescription:"a name"`
			}
		}) (*httpapi.None, error) {
			return httpapi.Changed(sqlc.New(req.Tx).RenameExam(ctx, sqlc.RenameExamParams{ID: in.ID, Name: strings.TrimSpace(in.Body.Name)}))
		})

	httpapi.Route(r, httpapi.Op{Method: "DELETE", Path: "/exams/{id}", Permission: "exams:manage", Summary: "Remove an exam that has no marks", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.None, error) {
			return httpapi.Changed(sqlc.New(req.Tx).DeleteExam(ctx, in.ID))
		})

	httpapi.Route(r, httpapi.Op{Method: "PUT", Path: "/exams/{id}/papers", Permission: "exams:manage", Summary: "Set the papers for one or more classes, replacing what they had", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			httpapi.ByID
			Body struct {
				ClassIDs []uuid.UUID  `json:"classIds" minItems:"1" maxItems:"30" nullable:"false"`
				Papers   []PaperInput `json:"papers" maxItems:"30" nullable:"false"`
			}
		}) (*httpapi.None, error) {
			q := sqlc.New(req.Tx)
			if e, err := q.LockExam(ctx, in.ID); err != nil {
				return nil, err
			} else if e.PublishedAt != nil {
				return nil, errClosed
			}
			e, err := q.GetExam(ctx, in.ID)
			if err != nil {
				return nil, err
			}
			if err := httpapi.Invalid(checkPapers(in.Body.Papers, e.YearStarts, e.YearEnds)); err != nil {
				return nil, err
			}
			keep := []uuid.UUID{}
			for _, p := range in.Body.Papers {
				keep = append(keep, p.SubjectID)
			}
			for _, class := range in.Body.ClassIDs {
				if err := q.DropPapers(ctx, sqlc.DropPapersParams{ExamID: in.ID, ClassID: class, Keep: keep}); err != nil {
					return nil, err
				}
				for _, p := range in.Body.Papers {
					if err := q.SavePaper(ctx, sqlc.SavePaperParams{SchoolID: req.School, ExamID: in.ID, ClassID: class, SubjectID: p.SubjectID,
						MaxMarks: p.MaxMarks, InternalMax: p.InternalMax, Date: p.Date, StartsAt: p.StartsAt, EndsAt: p.EndsAt}); err != nil {
						return nil, err
					}
				}
			}
			if n, err := q.MarksAbovePaper(ctx, in.ID); err != nil {
				return nil, err
			} else if n > 0 {
				return nil, huma.Error409Conflict(fmt.Sprintf("%d marks already entered are above the new maximum. Correct them first.", n))
			}
			return nil, nil
		})

	httpapi.Route(r, httpapi.Op{Method: "POST", Path: "/exams/{id}/publish", Permission: "exams:manage", Summary: "Make the report cards, close marking and tell families", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.None, error) {
			return nil, Publish(ctx, req.Tx, req.School, in.ID)
		})

	httpapi.Route(r, httpapi.Op{Method: "DELETE", Path: "/exams/{id}/publish", Permission: "exams:manage", Summary: "Withdraw the report cards so marks can be corrected", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.None, error) {
			q := sqlc.New(req.Tx)
			if _, err := q.LockExam(ctx, in.ID); err != nil {
				return nil, err
			}
			if err := q.DeleteReportCards(ctx, in.ID); err != nil {
				return nil, err
			}
			if err := q.WithdrawReportNotices(ctx, in.ID); err != nil {
				return nil, err
			}
			return nil, q.SetExamPublished(ctx, sqlc.SetExamPublishedParams{ID: in.ID, Published: false})
		})
}

// Publish copies everyone's results into report cards. Nothing may be missing.
func Publish(ctx context.Context, tx pgx.Tx, school, exam uuid.UUID) error {
	q := sqlc.New(tx)
	e, err := q.LockExam(ctx, exam)
	if err != nil {
		return err
	}
	if e.PublishedAt != nil {
		return huma.Error409Conflict("These results are already published.")
	}
	sheets, err := q.ListMarkSheets(ctx, sqlc.ListMarkSheetsParams{ID: exam, Scope: int32(access.School)})
	if err != nil {
		return err
	}
	waiting := []string{}
	for _, s := range sheets {
		if s.Done < s.Students {
			waiting = append(waiting, s.Section+" "+s.Subject)
		}
	}
	if len(waiting) > 0 {
		more := ""
		if len(waiting) > 3 {
			more = fmt.Sprintf(" and %d more", len(waiting)-3)
		}
		return huma.Error409Conflict("Marks are missing in " + strings.Join(waiting[:min(3, len(waiting))], ", ") + more + ".")
	}
	found, err := loadResults(ctx, q, school, exam, nil)
	if err != nil {
		return err
	}
	if len(found) == 0 {
		return huma.Error409Conflict("No students sit this exam yet. Add papers for a class that has students.")
	}
	details, err := q.GetSchool(ctx, school)
	if err != nil {
		return err
	}
	scale, err := loadScale(ctx, q, school)
	if err != nil {
		return err
	}
	header, err := q.GetExam(ctx, exam)
	if err != nil {
		return err
	}
	days, err := q.ListExamAttendance(ctx, exam)
	if err != nil {
		return err
	}
	attendance := map[uuid.UUID]sqlc.ListExamAttendanceRow{}
	for _, d := range days {
		attendance[d.StudentID] = d
	}
	type row struct {
		StudentID uuid.UUID `json:"studentId"`
		SectionID uuid.UUID `json:"sectionId"`
		Card      Card      `json:"card"`
	}
	rows := make([]row, len(found))
	address := strings.Join(slices.DeleteFunc([]string{details.Address, details.City, details.State, details.Pin}, func(s string) bool { return s == "" }), ", ")
	for i, f := range found {
		d := attendance[f.ID]
		rows[i] = row{f.ID, f.SectionID, Card{School: details.Name, Address: address, Exam: header.Name, Year: header.Year, Section: f.Section,
			Student: f.Name, AdmissionNo: f.AdmissionNo, DateOfBirth: f.DateOfBirth, Guardians: f.Guardians, ClassTeacher: f.ClassTeacher,
			Result: f.Result, Days: d.Days, Attended: math.Round(d.Attended*10) / 10, Remark: f.Remark, IssuedOn: people.Today(), Scale: scale}}
	}
	data, err := json.Marshal(rows)
	if err != nil {
		return err
	}
	if err := q.CreateReportCards(ctx, sqlc.CreateReportCardsParams{SchoolID: school, ExamID: exam, Cards: data}); err != nil {
		return err
	}
	if err := q.SetExamPublished(ctx, sqlc.SetExamPublishedParams{ID: exam, Published: true}); err != nil {
		return err
	}
	return q.NotifyReportCards(ctx, exam)
}

func markRoutes(r httpapi.Router) {
	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/papers/{id}/sections/{sectionId}/marks", Permission: "marks:manage", Summary: "A section's marks for one paper"},
		func(ctx context.Context, req *httpapi.Request, in *SheetOfPaper) (*httpapi.One[MarkSheet], error) {
			q := sqlc.New(req.Tx)
			s, err := q.GetMarkSheet(ctx, sqlc.GetMarkSheetParams{PaperID: in.ID, SectionID: in.SectionID, Scope: int32(req.Scope)})
			if err != nil {
				return nil, err
			}
			out := MarkSheet{Exam: s.Exam, Section: s.Section, Subject: s.Subject, MaxMarks: s.MaxMarks, InternalMax: s.InternalMax, Published: s.PublishedAt != nil, Students: []MarkedStudent{}}
			rows, err := q.ListMarks(ctx, sqlc.ListMarksParams{PaperID: in.ID, SectionID: in.SectionID})
			for _, m := range rows {
				out.Students = append(out.Students, MarkedStudent(m))
			}
			return &httpapi.One[MarkSheet]{Body: out}, err
		})

	httpapi.Route(r, httpapi.Op{Method: "PUT", Path: "/papers/{id}/sections/{sectionId}/marks", Permission: "marks:manage", Summary: "Save marks. Students left out keep what they had", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			SheetOfPaper
			Body struct {
				Marks []MarkInput `json:"marks" maxItems:"200" nullable:"false"`
			}
		}) (*httpapi.None, error) {
			q := sqlc.New(req.Tx)
			// Locked before reading, so neither the maximum nor publishing can change underneath.
			if err := q.SharePaperExam(ctx, in.ID); err != nil {
				return nil, err
			}
			s, err := q.GetMarkSheet(ctx, sqlc.GetMarkSheetParams{PaperID: in.ID, SectionID: in.SectionID, Scope: int32(req.Scope)})
			if err != nil {
				return nil, err
			}
			if s.PublishedAt != nil {
				return nil, errClosed
			}
			rows, err := q.ListMarks(ctx, sqlc.ListMarksParams{PaperID: in.ID, SectionID: in.SectionID})
			if err != nil {
				return nil, err
			}
			names := map[uuid.UUID]string{}
			for _, m := range rows {
				names[m.ID] = m.Name
			}
			for _, m := range in.Body.Marks {
				name, ok := names[m.ID]
				switch {
				case !ok:
					return nil, huma.Error409Conflict("The students in this section have changed. Open the page again.")
				case m.Absent && m.Score != nil:
					return nil, huma.Error422UnprocessableEntity(name + " can't be absent and have marks.")
				case m.Score != nil && *m.Score > float64(s.MaxMarks):
					return nil, huma.Error422UnprocessableEntity(fmt.Sprintf("%s can't have more than %d marks.", name, s.MaxMarks))
				case m.Internal != nil && *m.Internal > float64(s.InternalMax):
					return nil, huma.Error422UnprocessableEntity(fmt.Sprintf("%s can't have more than %d internal marks.", name, s.InternalMax))
				}
				if !m.Absent && m.Score == nil && m.Internal == nil {
					err = q.ClearMark(ctx, sqlc.ClearMarkParams{PaperID: in.ID, StudentID: m.ID})
				} else {
					err = q.SaveMark(ctx, sqlc.SaveMarkParams{SchoolID: req.School, PaperID: in.ID, StudentID: m.ID, Absent: m.Absent, Score: m.Score, Internal: m.Internal})
				}
				if err != nil {
					return nil, err
				}
			}
			return nil, nil
		})

	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/exams/{id}/sections/{sectionId}", Permission: "exams:read", Summary: "A section's results and remarks"},
		func(ctx context.Context, req *httpapi.Request, in *SectionOfExam) (*httpapi.One[ResultSheet], error) {
			q := sqlc.New(req.Tx)
			s, err := q.GetResultSheet(ctx, sqlc.GetResultSheetParams{ExamID: in.ID, SectionID: in.SectionID, Scope: int32(req.Scope)})
			if err != nil {
				return nil, err
			}
			found, err := loadResults(ctx, q, req.School, in.ID, &in.SectionID)
			if err != nil {
				return nil, err
			}
			cards, err := q.ListSectionCards(ctx, sqlc.ListSectionCardsParams{ExamID: in.ID, SectionID: in.SectionID, Scope: int32(req.Scope)})
			if err != nil {
				return nil, err
			}
			ids := map[uuid.UUID]*uuid.UUID{}
			for _, c := range cards {
				ids[c.StudentID] = &c.ID
			}
			out := ResultSheet{Exam: s.Exam, Year: s.Year, Section: s.Section, Published: s.PublishedAt != nil, Yours: s.Yours, Students: []ResultStudent{}}
			for _, f := range found {
				out.Students = append(out.Students, ResultStudent{ID: f.ID, Name: f.Name, AdmissionNo: f.AdmissionNo, CardID: ids[f.ID], Result: f.Result, Remark: f.Remark})
			}
			return &httpapi.One[ResultSheet]{Body: out}, nil
		})

	httpapi.Route(r, httpapi.Op{Method: "PUT", Path: "/exams/{id}/sections/{sectionId}/remarks", Permission: "marks:manage", Summary: "Save the class teacher's remarks", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			SectionOfExam
			Body struct {
				Remarks []struct {
					ID   uuid.UUID `json:"id" doc:"The student"`
					Text string    `json:"text" maxLength:"300"`
				} `json:"remarks" maxItems:"200" nullable:"false"`
			}
		}) (*httpapi.None, error) {
			q := sqlc.New(req.Tx)
			if err := q.ShareExam(ctx, in.ID); err != nil {
				return nil, err
			}
			s, err := q.GetResultSheet(ctx, sqlc.GetResultSheetParams{ExamID: in.ID, SectionID: in.SectionID, Scope: int32(req.Scope)})
			if err != nil {
				return nil, err
			}
			if !s.Yours {
				return nil, huma.Error403Forbidden("The class teacher writes these remarks.")
			}
			if s.PublishedAt != nil {
				return nil, errClosed
			}
			rows, err := q.ListResultStudents(ctx, sqlc.ListResultStudentsParams{ExamID: in.ID, SectionID: &in.SectionID})
			if err != nil {
				return nil, err
			}
			for _, m := range in.Body.Remarks {
				if !slices.ContainsFunc(rows, func(s sqlc.ListResultStudentsRow) bool { return s.ID == m.ID }) {
					return nil, huma.Error409Conflict("The students in this section have changed. Open the page again.")
				}
				if text := strings.Join(strings.Fields(m.Text), " "); text == "" {
					err = q.DeleteRemark(ctx, sqlc.DeleteRemarkParams{ExamID: in.ID, StudentID: m.ID})
				} else {
					err = q.SaveRemark(ctx, sqlc.SaveRemarkParams{SchoolID: req.School, ExamID: in.ID, StudentID: m.ID, Body: text})
				}
				if err != nil {
					return nil, err
				}
			}
			return nil, nil
		})
}

func cardRoutes(r httpapi.Router) {
	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/students/{id}/results", Permission: "results:read", Summary: "A student's report cards and coming papers"},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.One[StudentResults], error) {
			q := sqlc.New(req.Tx)
			s, err := q.GetStudent(ctx, sqlc.GetStudentParams{ID: in.ID, Scope: int32(req.Scope)})
			if err != nil {
				return nil, err
			}
			out := StudentResults{Student: s.Name, Cards: []StudentCard{}, Upcoming: []StudentPaper{}}
			cards, err := q.ListStudentCards(ctx, sqlc.ListStudentCardsParams{StudentID: in.ID, Scope: int32(req.Scope)})
			if err != nil {
				return nil, err
			}
			for _, c := range cards {
				out.Cards = append(out.Cards, StudentCard(c))
			}
			papers, err := q.ListStudentPapers(ctx, sqlc.ListStudentPapersParams{StudentID: in.ID, Scope: int32(req.Scope)})
			for _, p := range papers {
				out.Upcoming = append(out.Upcoming, StudentPaper(p))
			}
			return &httpapi.One[StudentResults]{Body: out}, err
		})

	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/report-cards/{id}", Permission: "results:read", Summary: "A published report card"},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*httpapi.One[ReportCard], error) {
			c, err := sqlc.New(req.Tx).GetReportCard(ctx, sqlc.GetReportCardParams{ID: in.ID, Scope: int32(req.Scope)})
			if err != nil {
				return nil, err
			}
			out := ReportCard{ID: c.ID, StudentID: c.StudentID}
			return &httpapi.One[ReportCard]{Body: out}, json.Unmarshal(c.Data, &out.Card)
		})

	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/report-cards/{id}/pdf", Permission: "results:read", Summary: "A report card as a PDF"},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.ByID) (*pdfFile, error) {
			q := sqlc.New(req.Tx)
			c, err := q.GetReportCard(ctx, sqlc.GetReportCardParams{ID: in.ID, Scope: int32(req.Scope)})
			if err != nil {
				return nil, err
			}
			return servePDF(ctx, q, req.School, "report-card", []json.RawMessage{c.Data})
		})

	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/exams/{id}/sections/{sectionId}/report-cards", Permission: "exams:read", Summary: "A section's report cards as one PDF, to print"},
		func(ctx context.Context, req *httpapi.Request, in *SectionOfExam) (*pdfFile, error) {
			q := sqlc.New(req.Tx)
			cards, err := q.ListSectionCards(ctx, sqlc.ListSectionCardsParams{ExamID: in.ID, SectionID: in.SectionID, Scope: int32(req.Scope)})
			if err != nil {
				return nil, err
			}
			if len(cards) == 0 {
				return nil, huma.Error404NotFound("These results aren't published yet.")
			}
			rows := []json.RawMessage{}
			for _, c := range cards {
				rows = append(rows, c.Data)
			}
			return servePDF(ctx, q, req.School, "report-cards", rows)
		})
}
