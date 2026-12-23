import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "Project Asha · Search. Verify. Respond.",
  description: "AI-assisted missing person search and response coordination network.",
};

export default function RootLayout({ children }: Readonly<{ children: React.ReactNode }>) {
  return <html lang="en"><body>{children}</body></html>;
}
