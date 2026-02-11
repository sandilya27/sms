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
export const roleNames = (roles: string[]) => roles.map((r) => names[r] ?? r).join(", ");
