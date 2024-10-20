-- create video table --
CREATE SEQUENCE videos_id_seq;
create table videos (
    id integer PRIMARY KEY DEFAULT nextval('videos_id_seq'),
    user_id integer,
    aws_key varchar(255),
    name varchar(255)
);
-- create transcriptions table --
create SEQUENCE transcriptions_id_seq;
create table transcriptions (
    id integer PRIMARY KEY DEFAULT nextval('transcriptions_id_seq'),
    lang varchar(255),
    transcript json,
    video_id integer,
    chunk_id integer
);