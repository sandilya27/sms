package app

import (
	"bytes"
	"image"
	"image/png"
	"io"
	"net/http"
	"strings"
	"testing"
)

func pngOf(side int) []byte {
	var b bytes.Buffer
	check(png.Encode(&b, image.NewNRGBA(image.Rect(0, 0, side, side))))
	return b.Bytes()
}

func TestSchoolLook(t *testing.T) {
	admin := signIn(t, "admin2") // St. Mary's
	type look struct{ Name, Colours, Menu, Corners, Motto, Logo string }
	see := func() (l look) {
		(&client{t: t}).want(200, "GET", "/schools/st-marys/look", nil, &l) // no sign-in needed
		return l
	}
	before := see()
	body := func(colours string) obj {
		return obj{"colours": colours, "menu": "dark", "corners": "round", "motto": " Truth first "}
	}
	t.Cleanup(func() {
		admin.want(204, "PUT", "/school/look", obj{"colours": before.Colours, "menu": before.Menu, "corners": before.Corners, "motto": before.Motto}, nil)
	})

	admin.want(204, "PUT", "/school/look", body("#1a7f5b"), nil)
	if l := see(); l.Colours != "#1a7f5b" || l.Menu != "dark" || l.Corners != "round" || l.Motto != "Truth first" || l.Name != before.Name {
		t.Errorf("look: %+v", l)
	}
	for _, bad := range []string{"#fff", "red", "#1a7f5b;background:url(x)", "#1A7F5B"} {
		admin.want(422, "PUT", "/school/look", body(bad), nil)
	}
	for _, who := range []string{"principal", "teacher", "parent"} { // of other schools or roles
		c := signIn(t, who)
		if got := c.do("PUT", "/school/look", body("teal"), nil); got != 403 {
			t.Errorf("%s changed the look: %d", who, got)
		}
		if got := c.do("PUT", "/school/logo", obj{"image": pngOf(8)}, nil); got != 403 {
			t.Errorf("%s changed the logo: %d", who, got)
		}
	}

	// Only small, real PNGs are taken, and nothing hidden after the picture is served.
	admin.want(422, "PUT", "/school/logo", obj{"image": []byte("<svg onload=alert(1)>")}, nil)
	admin.want(422, "PUT", "/school/logo", obj{"image": pngOf(513)}, nil)
	admin.want(422, "PUT", "/school/logo", obj{"image": pngOf(64)[:50]}, nil)
	admin.want(204, "PUT", "/school/logo", obj{"image": append(pngOf(64), "<script>"...)}, nil)
	logo := see().Logo
	res := must(http.Get(srv.URL + "/api/v1/logos/" + logo))
	defer res.Body.Close()
	file := must(io.ReadAll(res.Body))
	if res.Header.Get("Content-Type") != "image/png" || !strings.Contains(res.Header.Get("Cache-Control"), "immutable") || bytes.Contains(file, []byte("<script>")) {
		t.Errorf("logo: %v", res.Header)
	}
	if _, err := png.Decode(bytes.NewReader(file)); err != nil {
		t.Error(err)
	}
	if n := one[int](t, `select count(*) from audit_logs where table_name = 'school_logos' and new_row ->> 'image' not in ('[changed]', '[hidden]')`); n != 0 {
		t.Errorf("%d pictures copied into the audit log", n)
	}

	admin.want(204, "DELETE", "/school/logo", nil, nil)
	if l := see(); l.Logo != "" {
		t.Errorf("logo still set: %q", l.Logo)
	}
	admin.want(404, "GET", "/logos/"+logo, nil, nil)
	admin.want(404, "GET", "/schools/nowhere/look", nil, nil)
}

func TestRecentAttendance(t *testing.T) {
	type day struct {
		Date            string
		Marks, Attended int64
	}
	var all, mine []day
	today := one[string](t, `select current_date::text`)
	signIn(t, "admin").want(200, "GET", "/attendance/recent?date="+today, nil, &all)
	signIn(t, "teacher").want(200, "GET", "/attendance/recent?date="+today, nil, &mine)
	days := one[int](t, `select count(distinct r.date) from attendance_registers r join schools s on s.id = r.school_id where s.code = 'greenfield' and r.date > current_date - 21 and r.date <= current_date`)
	if days == 0 {
		t.Skip("the academic year starts today, so there is nothing to look back on")
	}
	if len(all) != days || len(mine) == 0 {
		t.Fatalf("days: %d and %d, want %d", len(all), len(mine), days)
	}
	if a, m := all[0], mine[0]; m.Marks == 0 || m.Marks >= a.Marks || a.Attended > a.Marks {
		t.Errorf("a teacher sees only their own classes: school %+v, teacher %+v", a, m)
	}
	signIn(t, "accounts").want(403, "GET", "/attendance/recent?date="+today, nil, nil)
}
