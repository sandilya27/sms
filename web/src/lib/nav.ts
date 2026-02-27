/** The menu and the home page list, for what this person may open. */
export function navFor(can: (permission: string) => boolean, roles: string[]) {
  const has = (...r: string[]) => r.some((x) => roles.includes(x));
  const leads = has("school_admin", "principal", "vice_principal", "accountant");
  return [
    { href: "/students", label: leads ? "Students" : has("teacher") ? "My students" : has("parent") ? "My children" : "My record", detail: "Details, classes and guardians", show: can("students:read") },
    { href: "/classes", label: leads ? "Classes" : "My classes", detail: "Sections, seats and who teaches them", show: can("classes:read") },
    { href: "/attendance", label: "Attendance", detail: "Take registers and look back over a month", show: can("attendance:manage") },
    { href: has("teacher") && !leads ? "/timetable/mine" : "/timetable", label: "Timetable", detail: "Weekly lessons, periods and cover", show: can("timetable:read") },
    { href: "/leave", label: "Leave", detail: "Ask for leave and see what was decided", show: can("leave:read") },
    { href: "/announcements", label: "Announcements", detail: "News from the school", show: can("announcements:read") },
    { href: "/staff", label: leads ? "Staff" : "My staff record", detail: leads ? "Teachers and office staff" : "What the school has on file for you", show: can("employees:read") },
    { href: "/academic-years", label: "Academic years", detail: "Start and end dates for each year", show: can("academic_years:read") },
    { href: "/accounts", label: "Accounts", detail: "Who can sign in, and open invitations", show: can("roles:read") },
    { href: "/settings", label: "School settings", detail: "Name, colours and address", show: can("school:read") },
    { href: "/audit-log", label: "Audit log", detail: "Who changed what, and when", show: can("audit_logs:read") },
  ].filter((l) => l.show);
}
