"use client";

import { MoneyField, SendForm, TextField } from "@/components/send-form";

/** Bills one student for one thing. */
export function ChargeForm({ student }: { student: string }) {
  return (
    <SendForm path={`/students/${student}/invoices`} money={["amount"]} goTo="/invoices/:id" submit="Send invoice" className="grid gap-4"
      toBody={(v) => ({ title: v.title, dueOn: v.dueOn, lines: [{ name: v.title, amount: v.amount }] })}>
      <TextField name="title" label="What it is for" hint="For example, Lost library book" required maxLength={60} />
      <MoneyField name="amount" label="Rupees" />
      <TextField name="dueOn" label="Due date" type="date" required />
    </SendForm>
  );
}
