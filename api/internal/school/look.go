package school

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"image/png"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"

	"github.com/sandilya27/sms/api/internal/access"
	"github.com/sandilya27/sms/api/internal/db/sqlc"
	"github.com/sandilya27/sms/api/internal/httpapi"
)

type SchoolLook struct {
	Name string `json:"name"`
	access.Look
}

type logoFile struct {
	ContentType  string `header:"Content-Type"`
	CacheControl string `header:"Cache-Control"`
	Body         []byte
}

const logoSide = 512 // pixels; checked before decoding, so a small file can't unpack into a huge image

// cleanLogo keeps only the pixels of a PNG, so nothing else hidden in the file is ever served.
func cleanLogo(file []byte) ([]byte, error) {
	size, err := png.DecodeConfig(bytes.NewReader(file))
	if err != nil || size.Width > logoSide || size.Height > logoSide {
		return nil, httpapi.Invalid(map[string]string{"image": "must be a PNG no larger than 512 by 512 pixels"})
	}
	img, err := png.Decode(bytes.NewReader(file))
	if err != nil {
		return nil, httpapi.Invalid(map[string]string{"image": "is damaged. Save it again and retry"})
	}
	var out bytes.Buffer
	err = png.Encode(&out, img)
	return out.Bytes(), err
}

func lookRoutes(r httpapi.Router) {
	httpapi.Route(r, httpapi.Op{Method: "PUT", Path: "/school/look", Permission: "school:manage", Summary: "Change how the school's pages look", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *httpapi.One[access.Look]) (*httpapi.None, error) {
			l := in.Body
			return nil, sqlc.New(req.Tx).UpdateLook(ctx, sqlc.UpdateLookParams{ID: req.School, Colours: l.Colours, Menu: l.Menu, Corners: l.Corners, Motto: strings.TrimSpace(l.Motto)})
		})
	httpapi.Route(r, httpapi.Op{Method: "PUT", Path: "/school/logo", Permission: "school:manage", Summary: "Save the school's logo. Anyone with its address can see it", Status: 204},
		func(ctx context.Context, req *httpapi.Request, in *struct {
			Body struct {
				Image []byte `json:"image" maxLength:"700000" doc:"A PNG, base64"`
			}
		}) (*httpapi.None, error) {
			image, err := cleanLogo(in.Body.Image)
			if err != nil {
				return nil, err
			}
			sum := sha256.Sum256(image)
			hash, q := hex.EncodeToString(sum[:16]), sqlc.New(req.Tx)
			if err := q.SaveLogo(ctx, sqlc.SaveLogoParams{SchoolID: req.School, Hash: hash, Image: image}); err != nil {
				return nil, err
			}
			return nil, q.SetLogo(ctx, sqlc.SetLogoParams{ID: req.School, Logo: hash})
		})
	httpapi.Route(r, httpapi.Op{Method: "DELETE", Path: "/school/logo", Permission: "school:manage", Summary: "Remove the school's logo", Status: 204},
		func(ctx context.Context, req *httpapi.Request, _ *httpapi.None) (*httpapi.None, error) {
			q := sqlc.New(req.Tx)
			if err := q.DeleteLogo(ctx, req.School); err != nil {
				return nil, err
			}
			return nil, q.SetLogo(ctx, sqlc.SetLogoParams{ID: req.School})
		})

	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/logos/{hash}", Permission: httpapi.Public, Summary: "A school's logo"},
		func(ctx context.Context, _ *httpapi.Request, in *struct {
			Hash string `path:"hash" pattern:"^[0-9a-f]{32}$"`
		}) (*logoFile, error) {
			var image []byte
			if err := r.Pool.QueryRow(ctx, `select find_logo($1)`, in.Hash).Scan(&image); err != nil {
				return nil, err
			}
			if image == nil {
				return nil, huma.Error404NotFound("No such logo.")
			}
			// The address changes with the picture, so browsers may keep it for good.
			return &logoFile{"image/png", "public, max-age=31536000, immutable", image}, nil
		})
	httpapi.Route(r, httpapi.Op{Method: "GET", Path: "/schools/{code}/look", Permission: httpapi.Public, Summary: "What a school's own sign-in page shows"},
		func(ctx context.Context, _ *httpapi.Request, in *struct {
			Code string `path:"code" maxLength:"30"`
		}) (*httpapi.One[SchoolLook], error) {
			var s SchoolLook
			err := r.Pool.QueryRow(ctx, `select name, colours, menu, corners, motto, logo from find_school_look($1)`, in.Code).
				Scan(&s.Name, &s.Colours, &s.Menu, &s.Corners, &s.Motto, &s.Logo)
			if errors.Is(err, pgx.ErrNoRows) {
				err = huma.Error404NotFound("No school uses that address.")
			}
			return &httpapi.One[SchoolLook]{Body: s}, err
		})
}
