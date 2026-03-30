const names: Record<string, string> = {
  school_admin: "School Admin",
  principal: "Principal",
  vice_principal: "Vice Principal",
  teacher: "Teacher",
  accountant: "Accountant",
  student: "Student",
  parent: "Parent",
  staff: "Staff",
};
/** Roles that staff can be invited to. */
export const staffRoles = ["teacher", "staff", "accountant", "vice_principal", "principal", "school_admin"].map((r) => ({ value: r, label: names[r] }));
export const roleNames = (roles: string[]) => roles.map((r) => names[r] ?? r).join(", ");

/** Parts of the school that someone on the staff can run besides their role. */
export const duties = [["library", "Library"], ["transport", "Transport"], ["hostel", "Hostel"]] as const;
export const dutyNames = (held: string[]) => duties.filter(([d]) => held.includes(d)).map(([, name]) => name).join(", ");
