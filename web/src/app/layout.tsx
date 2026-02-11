import type { Metadata } from "next";
import { Anek_Latin } from "next/font/google";
import "./globals.css";

// Anek has matching families for the major Indian scripts, for when we translate.
const anek = Anek_Latin({ subsets: ["latin", "latin-ext"], axes: ["wdth"], variable: "--font-anek" });

export const metadata: Metadata = {
  title: { default: "School ERP", template: "%s · School ERP" },
  description: "Attendance, exams, fees and daily work for schools.",
};

export default function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html lang="en" className={anek.variable}>
      <body>{children}</body>
    </html>
  );
}
