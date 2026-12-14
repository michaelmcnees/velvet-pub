-- The tables the Stash importer reads, as they stand in Stash v0.31 (schema 85), trimmed to the columns it uses.
CREATE TABLE schema_migrations (version uint64 NOT NULL, dirty bool NOT NULL);
CREATE TABLE folders (id integer PRIMARY KEY, basename varchar(255) NOT NULL, path varchar(255) NOT NULL, parent_folder_id integer, mod_time datetime NOT NULL DEFAULT '2024-01-01');
CREATE TABLE files (id integer PRIMARY KEY, basename varchar(255) NOT NULL, zip_file_id integer, parent_folder_id integer NOT NULL, size integer NOT NULL DEFAULT 0, mod_time datetime NOT NULL DEFAULT '2024-01-01');
CREATE TABLE files_fingerprints (file_id integer NOT NULL, type varchar(255) NOT NULL, fingerprint blob NOT NULL, PRIMARY KEY (file_id, type, fingerprint));
CREATE TABLE studios (id integer PRIMARY KEY, name varchar(255) NOT NULL, parent_id integer, details text, rating tinyint);
CREATE TABLE studio_urls (studio_id integer NOT NULL, position integer NOT NULL, url varchar(255) NOT NULL);
CREATE TABLE tags (id integer PRIMARY KEY, name varchar(255), description text);
CREATE TABLE performers (id integer PRIMARY KEY, name varchar(255) NOT NULL, disambiguation varchar(255), gender varchar(20), birthdate date, country varchar(255), favorite boolean NOT NULL DEFAULT '0', details text);
CREATE TABLE performer_aliases (performer_id integer NOT NULL, alias varchar(255) NOT NULL);
CREATE TABLE performer_urls (performer_id integer NOT NULL, position integer NOT NULL, url varchar(255) NOT NULL);
CREATE TABLE scenes (id integer PRIMARY KEY, title varchar(255), details text, date date, rating tinyint, studio_id integer);
CREATE TABLE scenes_files (scene_id integer NOT NULL, file_id integer NOT NULL, "primary" boolean NOT NULL);
CREATE TABLE scenes_tags (scene_id integer, tag_id integer);
CREATE TABLE performers_scenes (performer_id integer, scene_id integer);
CREATE TABLE images (id integer PRIMARY KEY, title varchar(255), details text, date date, rating tinyint, studio_id integer);
CREATE TABLE images_files (image_id integer NOT NULL, file_id integer NOT NULL, "primary" boolean NOT NULL);
CREATE TABLE images_tags (image_id integer, tag_id integer);
CREATE TABLE performers_images (performer_id integer, image_id integer);
