-- Create artists table
create table if not exists artists
(
    id text primary key,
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

-- Create cache metadata table to track TTL
create table if not exists cache_metadata
(
    id text primary key,
    type text not null, -- 'artist', 'album', 'song', 'index'
    ttl_seconds integer not null default 604800, -- default 7 days (7*24*3600)
    last_updated datetime default current_timestamp,
    created_at datetime default current_timestamp
);

-- indexes for better performance
create index if not exists idx_albums_artist_parent on albums(parent);
create index if not exists idx_songs_album_parent on songs(parent);
create index if not exists idx_cache_metadata_type on cache_metadata(type);
