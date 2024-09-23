-- create video table --
create table videos (
    id integer,
    user_id integer,
    aws_key varchar(255),
    name varchar(255)
);
-- create transcriptions table --
create table transcriptions (
    id SERIAL PRIMARY KEY,
    lang varchar(255),
    transcript json,
    video_id integer,
    chunk_id integer
);
