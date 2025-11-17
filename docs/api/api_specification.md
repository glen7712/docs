# VibeTribe API Specification

This document provides a specification for the APIs of the VibeTribe microservices. The API is exposed through a central GraphQL gateway, which routes requests to the appropriate RESTful or GraphQL microservices.

## 1. User Service

### REST Endpoints

- `POST /users/register` - Register a new user.
- `POST /users/login` - Authenticate a user and return a JWT.
- `GET /users/:userId` - Get user profile information.
- `PUT /users/:userId` - Update user profile information.
- `GET /users/:userId/preferences` - Get user preferences.
- `PUT /users/:userId/preferences` - Update user preferences.

## 2. Music Service

### REST Endpoints

- `GET /search` - Search for songs, artists, and albums.
- `GET /artists/:artistId` - Get artist details.
- `GET /albums/:albumId` - Get album details.
- `GET /songs/:songId` - Get song details.
- `GET /songs/:songId/lyrics` - Get song lyrics.

## 3. Playlist Service

### REST Endpoints

- `GET /users/:userId/playlists` - Get all playlists for a user.
- `POST /users/:userId/playlists` - Create a new playlist.
- `GET /playlists/:playlistId` - Get a single playlist.
- `PUT /playlists/:playlistId` - Update a playlist.
- `DELETE /playlists/:playlistId` - Delete a playlist.
- `POST /playlists/:playlistId/songs` - Add a song to a playlist.
- `DELETE /playlists/:playlistId/songs/:songId` - Remove a song from a playlist.

## 4. Social Service

### REST Endpoints

- `GET /users/:userId/followers` - Get a user's followers.
- `GET /users/:userId/following` - Get who a user is following.
- `POST /users/:userId/follow` - Follow a user.
- `POST /users/:userId/unfollow` - Unfollow a user.
- `GET /users/:userId/feed` - Get the user's activity feed.

## 5. AI/ML Service

### GraphQL Mutations

- `startDjSession(userId: ID!, personality: String!, mode: String!): DjSession` - Start a new AI DJ session.

### GraphQL Queries

- `getRecommendations(userId: ID!): [Song]` - Get music recommendations for a user.

## 6. Real-time Service

### WebSocket Events

- `connect` - A client connects to the real-time service.
- `disconnect` - A client disconnects from the real-time service.
- `syncDevice` - Sync playback across multiple devices.
- `updatePresence` - Update user's online status.

## 7. Visual Travel Player Service

### REST Endpoints

- `GET /destinations` - Get a list of destinations.
- `GET /destinations/:destinationId` - Get details for a specific destination.
- `GET /destinations/:destinationId/visuals` - Get visual content for a destination.

## 8. Android TV Dancing Cartoon Service

### REST Endpoints

- `GET /characters` - Get a list of available cartoon characters.
- `GET /characters/:characterId` - Get details for a specific character.
- `GET /users/:userId/customizations` - Get a user's character customizations.
- `POST /users/:userId/customizations` - Create or update a user's character customizations.

## 9. Multi-Bluetooth & Home Theater Service

### REST Endpoints

- `GET /users/:userId/devices` - Get a user's saved Bluetooth devices.
- `POST /users/:userId/devices` - Add a new Bluetooth device.
- `GET /users/:userId/device-groups` - Get a user's device groups.
- `POST /users/:userId/device-groups` - Create a new device group.
- `GET /users/:userId/home-theater-setups` - Get a user's home theater setups.
- `POST /users/:userId/home-theater-setups` - Create a new home theater setup.
