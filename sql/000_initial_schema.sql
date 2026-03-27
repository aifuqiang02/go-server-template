create table if not exists articles (
    id bigserial primary key,
    title text not null,
    body text not null default '',
    created_at timestamptz not null default now()
);
