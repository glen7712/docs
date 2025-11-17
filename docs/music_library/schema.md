# Music Library JSON Schema

This document defines the JSON schema for the VibeTribe music library.

```json
{
  "type": "array",
  "items": {
    "type": "object",
    "properties": {
      "artist": {
        "type": "string",
        "description": "The name of the artist."
      },
      "albums": {
        "type": "array",
        "items": {
          "type": "object",
          "properties": {
            "title": {
              "type": "string",
              "description": "The title of the album."
            },
            "year": {
              "type": "integer",
              "description": "The year the album was released."
            },
            "songs": {
              "type": "array",
              "items": {
                "type": "object",
                "properties": {
                  "title": {
                    "type": "string",
                    "description": "The title of the song."
                  },
                  "duration": {
                    "type": "string",
                    "description": "The duration of the song in MM:SS format."
                  }
                },
                "required": ["title", "duration"]
              }
            }
          },
          "required": ["title", "year", "songs"]
        }
      },
      "genre": {
        "type": "string",
        "description": "The primary genre of the artist."
      },
      "country_of_origin": {
        "type": "string",
        "description": "The country the artist is from."
      },
      "fun_facts": {
        "type": "array",
        "items": {
          "type": "string",
          "description": "Interesting facts about the artist or their music."
        }
      },
      "licensing_disclaimer": {
        "type": "string",
        "description": "A disclaimer about the source of the data and that no audio is provided.",
        "default": "The metadata in this library is sourced from Discogs and its community of contributors. VibeTribe does not claim ownership of this data and provides it for informational purposes only. No audio files are stored or distributed by VibeTribe."
      }
    },
    "required": ["artist", "albums", "genre", "country_of_origin"]
  }
}
```
