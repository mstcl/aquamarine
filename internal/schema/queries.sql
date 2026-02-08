-- name: IncrementSyncID :one
update global_metadata
set value = value + 1
where key = 'current_sync_id'
returning value;

-- name: GetArtist :one
select id, name, album_count, created_at, updated_at
from artists
where id = ?
;

-- name: GetArtists :many
select id, name, album_count, created_at, updated_at
from artists
;

-- name: UpsertArtist :exec
insert into artists(id, name, album_count, created_at, updated_at, sync_id)
values (?, ?, ?, current_timestamp, current_timestamp, ?)
on conflict(id) do update
set name = excluded.name,
	sync_id = excluded.sync_id,
    album_count = excluded.album_count,
    updated_at = current_timestamp
;

-- name: GetAlbum :one
select al.id, al.name, al.genre, al.year, al.song_count, al.duration, al.parent, ar.name as parent_name, al.created_at, al.updated_at
from albums al
join artists ar on al.parent = ar.id
where al.id = ?
limit 1
;

-- name: GetAlbums :many
select al.id, al.name, al.genre, al.year, al.song_count, al.duration, al.parent, ar.name as parent_name, al.created_at, al.updated_at
from albums al
join artists ar on al.parent = ar.id
order by al.name
;

-- name: GetAlbumsByArtist :many
select al.id, al.name, al.genre, al.year, al.song_count, al.duration, al.parent, ar.name as parent_name, al.created_at, al.updated_at
from albums al
join artists ar on al.parent = ar.id
where al.parent = ?
order by al.name
;

-- name: UpsertAlbum :exec
insert into albums (id, name, genre, year, song_count, duration, parent, created_at, updated_at, sync_id)
values (?, ?, ?, ?, ?, ?, ?, current_timestamp, current_timestamp, ?)
on conflict(id) do update
set name = excluded.name,
	sync_id = excluded.sync_id,
    genre = excluded.genre,
    year = excluded.year,
    song_count = excluded.song_count,
    duration = excluded.duration,
    parent = excluded.parent,
    updated_at  = current_timestamp
;

-- :: songs

-- name: GetSong :one
select s.id, s.suffix, s.title, s.parent, ar.name as "parent_name", al.name as "artist_name", s.type, s.track, s.disc_number, s.bit_rate, s.duration, s.size, s.is_dir, s.created_at, s.updated_at
from songs s
join albums al on s.parent = al.id
join artists ar on al.parent = ar.id
where s.id = ?
limit 1;
;

-- name: GetSongs :many
select s.id, s.suffix, s.title, s.parent, ar.name as "parent_name", al.name as "artist_name", s.type, s.track, s.disc_number, s.bit_rate, s.duration, s.size, s.is_dir, s.created_at, s.updated_at
from songs s
join albums al on s.parent = al.id
join artists ar on al.parent = ar.id
order by s.title
;

-- name: GetSongsByAlbum :many
select s.id, s.suffix, s.title, s.parent, ar.name as "parent_name", al.name as "artist_name", s.type, s.track, s.disc_number, s.bit_rate, s.duration, s.size, s.is_dir, s.created_at, s.updated_at
from songs s
join albums al on s.parent = al.id
join artists ar on al.parent = ar.id
where s.parent = ?
order by s.title
;

-- name: UpsertSong :exec
insert into songs (id, suffix, title, parent, type, track, disc_number, bit_rate, duration, size, is_dir, created_at, updated_at, sync_id)
values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, current_timestamp, current_timestamp, ?)
on conflict(id) do update
set suffix = excluded.suffix,
	sync_id = excluded.sync_id,
    title = excluded.title,
    parent = excluded.parent,
    type = excluded.type,
    track = excluded.track,
    disc_number = excluded.disc_number,
    bit_rate = excluded.bit_rate,
    duration = excluded.duration,
    size = excluded.size,
    is_dir = excluded.is_dir,
    updated_at  = current_timestamp
;

-- name: GetSongsByArtist :many
select s.id, s.suffix, s.title, s.parent, s.type, s.track, s.disc_number, s.bit_rate, s.duration, s.size, s.is_dir, s.created_at, s.updated_at
from songs s
join albums al on s.parent = al.id
where al.parent = ?
;

-- name: GetArtistWithAlbums :many
select al.id, al.parent, al.name, al.genre, al.year, al.song_count, al.duration, al.parent, al.created_at, al.updated_at
from albums al
join artists ar on al.parent = ar.id
where ar.id = ?
;

-- name: GetAlbumWithSongs :many
select s.id, s.suffix, s.title, s.parent, s.type, s.track, s.disc_number, s.bit_rate, s.duration, s.size, s.is_dir, s.created_at, s.updated_at
from songs s
join albums al on s.parent = al.id
where al.id = ?
;

-- name: PruneArtists :exec
delete from artists where sync_id < ?;

-- name: PruneAlbums :exec
delete from albums where sync_id < ?;

-- name: PruneSongs :exec
delete from songs where sync_id < ?;
