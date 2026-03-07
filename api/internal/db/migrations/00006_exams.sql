-- +goose Up
-- One scale per school. Schools without a row use the default in the exams package.
create table grade_scales (
  id           uuid primary key default gen_random_uuid(),
  school_id    uuid not null unique references schools,
  bands        jsonb not null check (jsonb_typeof(bands) = 'array'), -- [{"name": "A1", "from": 91}], best first
  pass_percent int not null check (pass_percent between 0 and 100),
  created_at   timestamptz not null default now(),
  updated_at   timestamptz not null default now(),
  unique (school_id, id)
);

create table exams (
  id           uuid primary key default gen_random_uuid(),
  school_id    uuid not null references schools,
  year_id      uuid not null,
  name         text not null check (name <> ''),
  published_at timestamptz, -- while set, marks and remarks are closed
  created_at   timestamptz not null default now(),
  updated_at   timestamptz not null default now(),
  unique (school_id, id),
  foreign key (school_id, year_id) references academic_years (school_id, id)
);
create unique index exams_name on exams (school_id, year_id, lower(name));

-- One paper: a subject that a class sits in an exam.
create table exam_subjects (
  id           uuid primary key default gen_random_uuid(),
  school_id    uuid not null references schools,
  exam_id      uuid not null,
  class_id     uuid not null,
  subject_id   uuid not null,
  max_marks    int not null check (max_marks between 1 and 1000),
  internal_max int not null default 0 check (internal_max between 0 and 1000), -- 0: no internal assessment
  date         date, -- null: no sitting, such as a project
  starts_at    time,
  ends_at      time,
  created_at   timestamptz not null default now(),
  updated_at   timestamptz not null default now(),
  unique (school_id, id),
  constraint exam_subjects_once unique (school_id, exam_id, class_id, subject_id),
  check ((date is null) = (starts_at is null) and (date is null) = (ends_at is null) and starts_at < ends_at),
  foreign key (school_id, exam_id) references exams (school_id, id) on delete cascade,
  foreign key (school_id, class_id) references classes (school_id, id),
  foreign key (school_id, subject_id) references subjects (school_id, id)
);

-- No row means nothing has been entered yet.
create table marks (
  id         uuid primary key default gen_random_uuid(),
  school_id  uuid not null references schools,
  paper_id   uuid not null,
  student_id uuid not null,
  absent     boolean not null default false,
  score      numeric(5, 1) check (score >= 0),
  internal   numeric(5, 1) check (internal >= 0),
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  unique (school_id, id),
  constraint marks_once unique (school_id, paper_id, student_id),
  check (not (absent and score is not null)),
  constraint marks_paper foreign key (school_id, paper_id) references exam_subjects (school_id, id),
  foreign key (school_id, student_id) references students (school_id, id)
);
create index on marks (student_id);

create table remarks (
  id         uuid primary key default gen_random_uuid(),
  school_id  uuid not null references schools,
  exam_id    uuid not null,
  student_id uuid not null,
  body       text not null check (body <> ''),
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  unique (school_id, id),
  constraint remarks_once unique (school_id, exam_id, student_id),
  foreign key (school_id, exam_id) references exams (school_id, id) on delete cascade,
  foreign key (school_id, student_id) references students (school_id, id)
);

-- What the family was given, copied when the exam is published. Later changes to a
-- name, a grade scale or a class never reach it.
create table report_cards (
  id         uuid primary key default gen_random_uuid(),
  school_id  uuid not null references schools,
  exam_id    uuid not null,
  student_id uuid not null,
  section_id uuid not null,
  data       jsonb not null,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  unique (school_id, id),
  constraint report_cards_once unique (school_id, exam_id, student_id),
  foreign key (school_id, exam_id) references exams (school_id, id),
  foreign key (school_id, student_id) references students (school_id, id),
  foreign key (school_id, section_id) references sections (school_id, id)
);
create index on report_cards (student_id);

-- Subject teachers enter marks for their subject. The class teacher may enter any.
create function enters_marks(p_section uuid, p_subject uuid) returns boolean language sql stable as $$
  select exists (
    select from teaching_assignments t join employees m on m.id = t.employee_id
    where t.section_id = p_section and (t.subject_id = p_subject or t.subject_id is null)
      and m.user_id = current_app_user() and m.left_on is null)
$$;

-- +goose StatementBegin
do $$
declare t text;
begin
  foreach t in array array['grade_scales', 'exams', 'exam_subjects', 'marks', 'remarks', 'report_cards'] loop
    execute format('alter table %I enable row level security', t);
    execute format('create policy tenant on %I to app_school using (school_id = current_school()) with check (school_id = current_school())', t);
    execute format('grant select, insert, update on %I to app_school', t);
    execute format('create trigger audit after insert or update or delete on %I for each row execute function audit_row(%s)', t,
      case t when 'report_cards' then '''data''' else '' end);
  end loop;
end $$;
-- +goose StatementEnd
grant delete on exams, exam_subjects, marks, remarks, report_cards to app_school;

-- +goose Down
drop table report_cards, remarks, marks, exam_subjects, exams, grade_scales;
drop function enters_marks(uuid, uuid);
