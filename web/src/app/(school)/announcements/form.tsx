"use client";

import { useState } from "react";
import { SelectField, SendForm, TextArea, TextField } from "@/components/send-form";

const audiences = [{ value: "everyone", label: "Everyone" }, { value: "staff", label: "Staff" }, { value: "families", label: "Parents and students" }, { value: "section", label: "One class" }];

export function AnnouncementForm({ sections }: { sections: { value: string; label: string }[] }) {
  const [audience, setAudience] = useState("everyone");
  return (
    <SendForm path="/announcements" booleans={["email"]} submit="Post announcement" done="Posted.">
      <SelectField name="audience" label="For" value={audience} onChange={(e) => setAudience(e.target.value)} options={sections.length ? audiences : audiences.slice(0, 3)} />
      {audience === "section" && <SelectField name="sectionId" label="Class" required options={sections} />}
      <TextField name="title" label="Title" required maxLength={120} />
      <TextArea name="body" label="Message" required maxLength={5000} />
      <label className="flex min-h-9 cursor-pointer items-center gap-2"><input type="checkbox" name="email" className="size-5 accent-ink" /> Also send by email</label>
    </SendForm>
  );
}
