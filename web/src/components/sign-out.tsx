"use client";

import { useRouter } from "next/navigation";
import { send } from "@/lib/api";

export function SignOut({ className }: { className?: string }) {
  const router = useRouter();
  return (
    <button
      type="button"
      className={"cursor-pointer " + (className ?? "")}
      onClick={() => send("POST", "/auth/logout").then(() => { router.replace("/login"); router.refresh(); }, (e: Error) => alert(e.message))}
    >
      Sign out
    </button>
  );
}
