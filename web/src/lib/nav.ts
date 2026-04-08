export type NavItem = { href: string; label: string; icon: string; group: string };

/** The menu, for what this person may open, most used first within each group. */
export function navFor(can: (permission: string) => boolean, roles: string[]): NavItem[] {
  const has = (...r: string[]) => r.some((x) => roles.includes(x));
  const leads = has("school_admin", "principal", "vice_principal", "accountant");
  return [
    { href: "/students", label: leads ? "Students" : has("teacher") ? "My students" : has("parent") ? "My children" : "My record", icon: "students", group: "People", show: can("students:read") },
    { href: "/staff", label: leads ? "Staff" : "My staff record", icon: "staff", group: "People", show: can("employees:read") },
    { href: "/payslips", label: "My payslips", icon: "payslips", group: "People", show: can("payslips:read") && !can("payroll:report") },
    { href: "/classes", label: leads ? "Classes" : "My classes", icon: "classes", group: "People", show: can("classes:read") },
    { href: "/attendance", label: "Attendance", icon: "attendance", group: "School day", show: can("attendance:manage") },
    { href: has("teacher") && !leads ? "/timetable/mine" : "/timetable", label: "Timetable", icon: "timetable", group: "School day", show: can("timetable:read") },
    { href: "/exams", label: "Exams", icon: "exams", group: "School day", show: can("exams:read") },
    { href: "/leave", label: "Leave", icon: "leave", group: "School day", show: can("leave:read") },
    { href: "/announcements", label: "Announcements", icon: "announcements", group: "School day", show: can("announcements:read") },
    { href: "/library", label: "Library", icon: "library", group: "Facilities", show: can("library:read") },
    { href: "/transport", label: "Transport", icon: "transport", group: "Facilities", show: can("transport:read") },
    { href: "/hostel", label: "Hostel", icon: "hostel", group: "Facilities", show: can("hostel:read") },
    { href: "/admissions", label: "Admissions", icon: "admissions", group: "Office", show: can("admissions:read") },
    { href: "/fees", label: "Fees", icon: "fees", group: "Office", show: can("fees:report") },
    { href: "/reports", label: "Reports", icon: "reports", group: "Office", show: can("fees:report") || can("attendance:report") },
    { href: "/payroll", label: "Payroll", icon: "payroll", group: "Office", show: can("payroll:report") },
    { href: "/academic-years", label: "Academic years", icon: "years", group: "Office", show: can("academic_years:read") },
    { href: "/accounts", label: "Accounts", icon: "accounts", group: "Office", show: can("roles:read") },
    { href: "/branding", label: "Branding", icon: "branding", group: "Office", show: can("school:manage") },
    { href: "/settings", label: "School settings", icon: "settings", group: "Office", show: can("school:read") },
    { href: "/audit-log", label: "Audit log", icon: "log", group: "Office", show: can("audit_logs:read") },
  ].filter((l) => l.show);
}
