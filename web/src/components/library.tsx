"use client";

import { useState } from "react";
import { PersonPicker } from "@/components/person-picker";
import { SendForm, TextArea, TextField } from "@/components/send-form";
import { Notice } from "@/components/ui/status";
import type { Schemas } from "@/lib/api";
import { className, showDate } from "@/lib/format";
import { splitList } from "@/lib/utils";

type Borrower = Schemas["Borrower"];

const copies = (v: Record<string, unknown>) => ({ ...v, count: Number(v.count) || 0, numbers: splitList(v.numbers) });

function CopyFields({ first }: { first?: boolean }) {
  return (
    <>
      <TextField name="count" label="How many copies" type="number" min={first ? 0 : 1} max={50} defaultValue={1} hint="Each gets the next free number, such as LIB-00042" />
      <TextArea name="numbers" label="Or their own numbers" hint="If the books are numbered already, type one number on each line. They are used instead." className="min-h-20" />
    </>
  );
}

export function BookFields({ book }: { book?: Schemas["Book"] }) {
  return (
    <>
      <TextField name="title" label="Title" required maxLength={200} defaultValue={book?.title} />
      <TextField name="author" label="Author" maxLength={200} defaultValue={book?.author} />
      <TextField name="category" label="Category" hint="Such as Stories or Science" maxLength={60} defaultValue={book?.category} />
      <TextField name="shelf" label="Shelf" maxLength={30} defaultValue={book?.shelf} />
      <TextField name="isbn" label="ISBN" maxLength={20} defaultValue={book?.isbn} />
    </>
  );
}

export function NewBook() {
  return (
    <SendForm path="/books" submit="Add book" goTo="/library/:id" toBody={copies} className="grid gap-x-6 gap-y-5 sm:grid-cols-2">
      <BookFields /><span className="hidden sm:block" /><CopyFields first />
    </SendForm>
  );
}

export function AddCopies({ book }: { book: string }) {
  return <SendForm path={`/books/${book}/copies`} submit="Add copies" done="Added." toBody={copies} className="grid gap-4"><CopyFields /></SendForm>;
}

/** Lends one book after another to the same person, as they stand at the desk. */
export function LendForm({ max }: { max: number }) {
  const [person, setPerson] = useState<Borrower | null>(null);
  const [lent, setLent] = useState<Schemas["Lent"][]>([]);
  const pick = (p: Borrower | null) => { setPerson(p); setLent([]); };
  const holding = person ? person.holding + lent.length : 0;
  return (
    <div className="grid gap-5">
      <PersonPicker<Borrower> label="Student or staff member" path="/library/borrowers" picked={person} onPick={pick} detail={(p) => `${className(p.detail)}${p.detail && ", "}${p.number}`} />
      {person && (
        <>
          <p className="text-ink-soft">Has {holding} {holding === 1 ? "book" : "books"} now{person.kind === "student" && `, of ${max} allowed`}.</p>
          {lent.length > 0 && (
            <Notice tone="good"><ul>{lent.map((l, i) => <li key={i}>{l.title}, due back on {showDate(l.dueOn)}</li>)}</ul></Notice>
          )}
          <SendForm path="/loans" submit="Lend" extra={person.kind === "student" ? { studentId: person.id } : { employeeId: person.id }} onSaved={(a) => setLent((l) => [...l, a as Schemas["Lent"]])} className="grid gap-4">
            <TextField name="number" label="Number in the book" required maxLength={20} autoComplete="off" autoFocus />
          </SendForm>
        </>
      )}
    </div>
  );
}

export function ReturnForm() {
  const [back, setBack] = useState<Schemas["Returned"] | null>(null);
  return (
    <SendForm path="/loans/return" submit="Take back" onSaved={(a) => setBack(a as Schemas["Returned"])} className="grid gap-4">
      {back && <Notice tone={back.daysLate ? "warn" : "good"}>{back.title} is back from {back.borrower}{back.daysLate > 0 && `, ${back.daysLate} ${back.daysLate === 1 ? "day" : "days"} late`}.</Notice>}
      <TextField name="number" label="Number in the book" required maxLength={20} autoComplete="off" />
    </SendForm>
  );
}
