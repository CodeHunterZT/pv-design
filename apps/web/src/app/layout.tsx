import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "PV Design",
  description: "PV panel automatic design for operator sites",
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="zh-CN">
      <body>{children}</body>
    </html>
  );
}
