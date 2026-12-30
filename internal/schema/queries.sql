-- name: IncrementSyncID :one
update global_metadata
set value = value + 1
where key = 'current_sync_id'
returning value;

-- name: GetArtist :one
select sqlc.embed(artists)
from artists
where id = ?
;

-- name: GetArtists :many
select
	sqlc.embed(artists),
	COUNT(songs.id) AS song_count
from artists
left join albums on albums.parent = artists.id
left join songs on songs.parent = albums.id
group by artists.id, artists.name, artists.album_count
order by artists.name asc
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
select
	sqlc.embed(albums),
    artists.name as artist
from albums
join artists on albums.parent = artists.id
where albums.id = ?
limit 1
;

-- name: GetAlbums :many
select
	sqlc.embed(albums),
    artists.name AS artist
from albums
join artists on albums.parent = artists.id
order by albums.name
;

-- name: GetAlbumsByArtist :many
select
	sqlc.embed(albums),
    artists.name AS artist
from albums
join artists on albums.parent = artists.id
where albums.parent = ?
order by albums.name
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
select
    sqlc.embed(songs),
    artists.name as artist,
    albums.name as album,
    albums.genre as genre,
    albums.year as year
from songs
join albums on songs.parent = albums.id
join artists on albums.parent = artists.id
where songs.id = ?
limit 1
;

-- name: GetLastSyncTime :one
select updated_at as last_sync
from songs
order by updated_at desc
limit 1
;

-- name: GetSongs :many
select
    sqlc.embed(songs),
    artists.name as artist,
    albums.name as album
from songs
join albums on songs.parent = albums.id
join artists on albums.parent = artists.id
order by songs.title
;

-- name: GetSongsByAlbum :many
select
    sqlc.embed(songs),
    artists.name as artist,
    albums.name as album
from songs
join albums on songs.parent = albums.id
join artists on albums.parent = artists.id
where songs.parent = ?
order by
    songs.disc_number asc,
    songs.track asc,
    songs.title asc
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
select
    sqlc.embed(songs),
    albums.name as album_name,
    artists.name as artist_name
from songs
join albums on songs.parent = albums.id
join artists on albums.parent = artists.id
where artists.id = ?
;

-- name: PruneArtists :exec
delete from artists where sync_id < ?;

-- name: PruneAlbums :exec
delete from albums where sync_id < ?;

-- name: PruneSongs :exec
delete from songs where sync_id < ?;

-- name: SearchArtists :many
select
	sqlc.embed(artists),
	COUNT(songs.id) AS song_count
from artists
left join albums on albums.parent = artists.id
left join songs on songs.parent = albums.id
where artists.name like '%' || :query || '%'
group by artists.id, artists.name, artists.album_count
order by artists.name asc
;

-- name: SearchAlbums :many
select
    sqlc.embed(albums),
    artists.name as artist
from albums
join artists on albums.parent = artists.id
where (albums.name like '%' || :query || '%')
   or (artists.name like '%' || :query || '%')
order by
    case
        when albums.name like ?1 || '%' then 0
        when artists.name like ?1 || '%' then 1
        when albums.name like '%' || ?1 || '%' then 2
        else 3
    end,
    albums.name asc
;

-- name: SearchSongs :many
select
    sqlc.embed(songs),
    albums.name as album,
    artists.name as artist
from songs
join albums on songs.parent = albums.id
join artists on albums.parent = artists.id
where (songs.title like '%' || :query || '%')
   or (albums.name like '%' || :query || '%')
   or (artists.name like '%' || :query || '%')
order by
    artists.name asc,
    albums.name asc,
    songs.track asc,
    songs.title asc
;
