import { Tabs } from "@/components/tabs";

/** People who run the library, or check on it, see every loan. Others see their own. */
export function LibraryTabs({ current, can }: { current: string; can: (permission: string) => boolean }) {
  const manage = can("library:manage");
  return <Tabs label="Library" current={current} tabs={[
    ["/library", "Catalogue"],
    ...(manage ? [["/library/desk", "Lend and return"] as [string, string]] : []),
    ["/library/loans", seesAll(can) ? "Loans" : "Borrowed"],
  ]} />;
}

export const seesAll = (can: (permission: string) => boolean) => can("library:manage") || can("fees:report");
