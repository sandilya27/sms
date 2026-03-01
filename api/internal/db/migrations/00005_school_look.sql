-- +goose Up

-- How each school's pages look. Colours are one of ours by name, or the school's own as #rrggbb.
-- The website darkens a school's own colour as far as white text needs, so any value is safe.
alter table schools drop constraint schools_colours_check;
alter table schools
  add constraint schools_colours_check check (colours in ('bottle', 'maroon', 'navy', 'royal', 'plum', 'teal', 'rust', 'slate') or colours ~ '^#[0-9a-f]{6}$'),
  add column motto   text not null default '' check (length(motto) <= 80),
  add column menu    text not null default 'light' check (menu in ('light', 'colour', 'dark')),
  add column corners text not null default 'soft' check (corners in ('square', 'soft', 'round')),
  add column logo    text not null default ''; -- the hash of the image in school_logos, or empty
grant update (motto, menu, corners, logo) on schools to app_school;

create table school_logos (
  id         uuid primary key default gen_random_uuid(),
  school_id  uuid not null unique references schools,
  hash       text not null,
  image      bytea not null, -- always a PNG we encoded ourselves
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);
create index on school_logos (hash);
alter table school_logos enable row level security;
create policy tenant on school_logos to app_school using (school_id = current_school()) with check (school_id = current_school());
grant select, insert, update, delete on school_logos to app_school;
create trigger audit after insert or update or delete on school_logos for each row execute function audit_row('image');

-- A logo is shown before anyone signs in, so it is public to whoever has its address.
create function find_logo(p_hash text) returns bytea language sql stable security definer set search_path = public, pg_temp as $$
  select image from school_logos where hash = p_hash limit 1
$$;

-- What a school's own sign-in page shows. Nothing here is private.
create function find_school_look(p_code text)
returns table (name text, colours text, menu text, corners text, motto text, logo text)
language sql stable security definer set search_path = public, pg_temp as $$
  select name, colours, menu, corners, motto, logo from schools where code = lower(p_code) and status = 'active'
$$;

drop function find_invitation(bytea);
create function find_invitation(p_token bytea)
returns table (email text, role text, school text, colours text, logo text, motto text, has_account boolean)
language sql stable security definer set search_path = public, pg_temp as $$
  select i.email, i.role, s.name, s.colours, s.logo, s.motto, exists (select from users u where u.email = i.email)
  from invitations i join schools s on s.id = i.school_id
  where i.token_hash = p_token and i.accepted_at is null and i.expires_at > now() and s.status = 'active'
$$;
revoke execute on function find_logo(text), find_school_look(text), find_invitation(bytea) from public;
grant execute on function find_logo(text), find_school_look(text), find_invitation(bytea) to app;

-- +goose Down
drop function find_logo(text), find_school_look(text), find_invitation(bytea);
create function find_invitation(p_token bytea)
returns table (email text, role text, school text, colours text, has_account boolean)
language sql stable security definer set search_path = public, pg_temp as $$
  select i.email, i.role, s.name, s.colours, exists (select from users u where u.email = i.email)
  from invitations i join schools s on s.id = i.school_id
  where i.token_hash = p_token and i.accepted_at is null and i.expires_at > now() and s.status = 'active'
$$;
revoke execute on function find_invitation(bytea) from public;
grant execute on function find_invitation(bytea) to app;
drop table school_logos;
alter table schools drop column motto, drop column menu, drop column corners, drop column logo, drop constraint schools_colours_check;
update schools set colours = 'slate' where colours like '#%';
alter table schools add constraint schools_colours_check check (colours in ('bottle', 'maroon', 'navy', 'royal', 'plum', 'teal', 'rust', 'slate'));
