CREATE TABLE users (
    id SERIAL PRIMARY KEY ,
    email varchar(300) UNIQUE NOT NULL,
    password varchar(300) NOT NULL
)