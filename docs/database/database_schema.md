# VibeTribe Database Schema

This document outlines the database schema for the VibeTribe music streaming platform. The schema is designed to be scalable and support the platform's diverse feature set.

## 1. User Management

### `users`
- `user_id` (UUID, Primary Key)
- `username` (VARCHAR, Unique)
- `email` (VARCHAR, Unique)
- `password_hash` (VARCHAR)
- `profile_picture_url` (VARCHAR)
- `created_at` (TIMESTAMP)
- `updated_at` (TIMESTAMP)

### `user_preferences`
- `preference_id` (UUID, Primary Key)
- `user_id` (UUID, Foreign Key to `users`)
- `theme` (VARCHAR, e.g., 'dark', 'light')
- `audio_quality` (VARCHAR, e.g., 'standard', 'premium', 'hifi')
- `created_at` (TIMESTAMP)
- `updated_at` (TIMESTAMP)

## 2. Music Library

### `artists`
- `artist_id` (UUID, Primary Key)
- `name` (VARCHAR)
- `bio` (TEXT)
- `image_url` (VARCHAR)

### `albums`
- `album_id` (UUID, Primary Key)
- `title` (VARCHAR)
- `artist_id` (UUID, Foreign Key to `artists`)
- `release_date` (DATE)
- `cover_art_url` (VARCHAR)

### `songs`
- `song_id` (UUID, Primary Key)
- `title` (VARCHAR)
- `album_id` (UUID, Foreign Key to `albums`)
- `artist_id` (UUID, Foreign Key to `artists`)
- `duration` (INTEGER, in seconds)
- `genre` (VARCHAR)
- `bpm` (INTEGER)
- `audio_url` (VARCHAR)

### `music_library` (User's Liked Songs)
- `library_id` (UUID, Primary Key)
- `user_id` (UUID, Foreign Key to `users`)
- `song_id` (UUID, Foreign Key to `songs`)
- `added_at` (TIMESTAMP)

## 3. Playlists

### `playlists`
- `playlist_id` (UUID, Primary Key)
- `user_id` (UUID, Foreign Key to `users`)
- `name` (VARCHAR)
- `description` (TEXT)
- `is_public` (BOOLEAN)
- `created_at` (TIMESTAMP)
- `updated_at` (TIMESTAMP)

### `playlist_songs`
- `playlist_song_id` (UUID, Primary Key)
- `playlist_id` (UUID, Foreign Key to `playlists`)
- `song_id` (UUID, Foreign Key to `songs`)
- `added_at` (TIMESTAMP)

## 4. AI DJ Intelligence

### `ai_dj_sessions`
- `session_id` (UUID, Primary Key)
- `user_id` (UUID, Foreign Key to `users`)
- `dj_personality` (VARCHAR)
- `mode` (VARCHAR, e.g., 'discovery', 'favorites')
- `start_time` (TIMESTAMP)
- `end_time` (TIMESTAMP)

## 5. Visual Travel Player

### `destinations`
- `destination_id` (UUID, Primary Key)
- `name` (VARCHAR)
- `description` (TEXT)
- `location` (GEOMETRY)

### `visual_content`
- `content_id` (UUID, Primary Key)
- `destination_id` (UUID, Foreign Key to `destinations`)
- `content_type` (VARCHAR, e.g., 'image', 'video')
- `url` (VARCHAR)

### `sponsored_ads`
- `ad_id` (UUID, Primary Key)
- `destination_id` (UUID, Foreign Key to `destinations`)
- `sponsor_name` (VARCHAR)
- `ad_creative_url` (VARCHAR)

## 6. Android TV Dancing Cartoon

### `cartoon_characters`
- `character_id` (UUID, Primary Key)
- `name` (VARCHAR)
- `description` (TEXT)
- `asset_url` (VARCHAR)

### `dance_animations`
- `animation_id` (UUID, Primary Key)
- `character_id` (UUID, Foreign Key to `cartoon_characters`)
- `animation_name` (VARCHAR)
- `genre` (VARCHAR)
- `asset_url` (VARCHAR)

### `user_customizations`
- `customization_id` (UUID, Primary Key)
- `user_id` (UUID, Foreign Key to `users`)
- `character_id` (UUID, Foreign Key to `cartoon_characters`)
- `outfit` (VARCHAR)
- `color` (VARCHAR)

## 7. Multi-Bluetooth Connectivity & Home Theater Mode

### `bluetooth_devices`
- `device_id` (UUID, Primary Key)
- `user_id` (UUID, Foreign Key to `users`)
- `device_name` (VARCHAR)
- `device_type` (VARCHAR, e.g., 'speaker', 'headphones')
- `mac_address` (VARCHAR, Unique)

### `device_groups`
- `group_id` (UUID, Primary Key)
- `user_id` (UUID, Foreign Key to `users`)
- `group_name` (VARCHAR)

### `group_devices`
- `group_device_id` (UUID, Primary Key)
- `group_id` (UUID, Foreign Key to `device_groups`)
- `device_id` (UUID, Foreign Key to `bluetooth_devices`)

### `home_theater_setups`
- `setup_id` (UUID, Primary Key)
- `user_id` (UUID, Foreign Key to `users`)
- `setup_name` (VARCHAR)
- `configuration` (JSONB)

### `zone_management`
- `zone_id` (UUID, Primary Key)
- `user_id` (UUID, Foreign Key to `users`)
- `zone_name` (VARCHAR)
- `device_group_id` (UUID, Foreign Key to `device_groups`)
