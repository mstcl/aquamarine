-- Create metadata table
create table if not exists global_metadata (
    key text primary key,
    value integer
);

-- Initialize sync ID iterator
insert or ignore into global_metadata (key, value) values (
	'current_sync_id', 0
);

-- Create artists table
create table if not exists artists
(
    id text primary key,
    sync_id integer,
    name text not null,
    album_count integer default 0 not null,

	-- metadata
    created_at datetime default current_timestamp,
    updated_at datetime default current_timestamp
);

-- Create albums table
create table if not exists albums
(
    id text primary key,
    sync_id integer,
    parent text not null, -- artist id
    name text not null,
    genre text,
    year integer,
    song_count integer default 0,
    duration integer default 0, -- in seconds

	-- metadata
    created_at datetime default current_timestamp,
    updated_at datetime default current_timestamp,
    foreign key (parent) references artists(id) on delete cascade
);

-- Create songs table
create table if not exists songs
(
    id text primary key,
    sync_id integer,
    suffix text, -- flac/mp3 etc.
    title text not null, -- main song title
    parent text not null, -- parent album
    type text default 'music',
    track integer default 0,
    disc_number integer default 0,
    bit_rate integer default 0,
    duration integer default 0, -- in seconds
    size integer default 0, -- in bytes
    is_dir boolean default 0, -- important to know we can stream this

	-- metadata
    created_at datetime default current_timestamp,
    updated_at datetime default current_timestamp,
    foreign key (parent) references albums(id) on delete cascade
);

-- indexes for better performance
create index if not exists idx_albums_artist_parent on albums(parent);
create index if not exists idx_songs_album_parent on songs(parent);
create index if not exists idx_artists_sync on artists(sync_id);
create index if not exists idx_albums_sync on albums(sync_id);
create index if not exists idx_songs_sync on songs(sync_id);
