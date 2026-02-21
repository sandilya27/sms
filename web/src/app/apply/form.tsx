"use client";

import { SelectField, SendForm, TextField } from "@/components/send-form";
import { states } from "@/lib/format";

export function ApplyForm() {
  return (
    <SendForm path="/school-applications" submit="Send application" done="Application sent. We will email you once it has been checked." size="lg">
      <TextField name="schoolName" label="School name" autoComplete="organization" required maxLength={120} />
      <TextField name="city" label="City" autoComplete="address-level2" required maxLength={80} />
      <SelectField name="state" label="State" required empty="Choose" options={states} />
      <TextField name="contactName" label="Your name" autoComplete="name" required maxLength={120} />
      <TextField name="email" label="Your email" type="email" autoComplete="email" hint="The first admin account will use this address" required maxLength={254} />
      <TextField name="phone" label="Your mobile number" type="tel" autoComplete="tel" required maxLength={20} />
    </SendForm>
  );
}
