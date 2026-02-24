-- +goose Up

-- How each school's files from other software match ours, remembered for next time.
create table import_matches (
  id         uuid primary key default gen_random_uuid(),
  school_id  uuid not null references schools,
  list       text not null check (list in ('student_columns', 'employee_columns', 'classes')),
  source     text not null, -- as written in the file, simplified
  target     text not null, -- our field or section; empty means leave it out
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  unique (school_id, list, source)
);
alter table import_matches enable row level security;
create policy tenant on import_matches to app_school using (school_id = current_school()) with check (school_id = current_school());
grant select, insert, update on import_matches to app_school;
create trigger audit after insert or update or delete on import_matches for each row execute function audit_row();

-- Older records often have a parent's name and no phone. Without a phone we can't tell
-- whether two people with the same name are one person, so they are never merged.
alter table guardians drop constraint guardians_phone_check;
alter table guardians add constraint guardians_phone_check check (phone ~ '^(\+91[6-9][0-9]{9})?$');
drop index guardians_person;
create unique index guardians_person on guardians (school_id, phone, lower(name)) where phone <> '';

-- +goose Down
drop table import_matches;
drop index guardians_person;
create unique index guardians_person on guardians (school_id, phone, lower(name));
alter table guardians drop constraint guardians_phone_check;
alter table guardians add constraint guardians_phone_check check (phone ~ '^\+91[6-9][0-9]{9}$');
