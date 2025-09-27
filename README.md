# Spotify to YouTube Music 🎵➡️🎵

A simple two‑part tool to **export your liked songs from Spotify** and **like them on YouTube Music** automatically.

Inspired by paid migration services, this project is free and open‑source. It uses Go for fetching songs from Spotify and Python (with [`ytmusicapi`](https://ytmusicapi.readthedocs.io/)) for liking them on YouTube Music.

---

## ⚡ Features

- Fetches all your Spotify **Liked Songs** using the official Spotify API.
- Saves them into a structured JSON file.
- Reads that JSON and searches for the same songs on YouTube Music.
- Automatically “likes” each matching song on your YouTube Music account.
- Logs any songs that could not be matched for manual follow‑up.

---

## 📂 Project Structure

```
spotify-to-ytmusic
├── spotify/                # Go program to fetch Spotify liked songs
│   ├── main.go
│   ├── go.mod
│   └── go.sum
├── youtube/                # Python script to like songs on YouTube Music
│   ├── main.py
│   ├── requirements.txt
│   ├── headers_auth.json           # (your private file, kept local only)
│   └── headers_auth.json.example   # template showing expected structure
├── .gitignore
├── LICENSE                  # MIT License
└── README.md                # this file
```

---

## 🔧 Requirements

- Go **1.22+** (tested on 1.25.1)
- Python **3.10+** (tested on 3.13.7)
- A Spotify Developer account and app (for API access)
- A YouTube Music account logged in in Chrome/Edge/Firefox

---

## 🚀 Setup & Usage

### 1. Clone the Repository

```bash
git clone https://github.com/neilsmahajan/spotify-to-ytmusic.git
cd spotify-to-ytmusic
```

---

### 2. Export Liked Songs from Spotify (Go)

1. Go to [Spotify Developer Dashboard](https://developer.spotify.com/dashboard/), create an app, and add this redirect URI:

   ```
   http://127.0.0.1:3000/callback
   ```

2. Copy `spotify/.env.example` → `spotify/.env` and fill in your:

   ```
   SPOTIFY_ID=your_spotify_client_id
   SPOTIFY_SECRET=your_spotify_client_secret
   ```

   (these come from your Spotify Developer app)

3. Run the Go script:

   ```bash
   cd spotify
   go run .
   ```

4. A Spotify login page prints in your terminal → open it, log in, approve access.
5. The script paginates through all your liked songs (limit 50 per API call).

   ✅ Output:
   - You’ll see tracks printed in the terminal.
   - A file `spotify/spotify_liked.json` is created with all your liked songs (e.g. 3,254 tracks).

---

### 3. Authenticate YouTube Music

Unlike Spotify, YouTube doesn’t expose a user-friendly API. We trickle in using your browser session headers.

1. Open [YouTube Music](https://music.youtube.com) in Chrome (while logged in).
2. Open **DevTools → Network tab**, refresh the page.
3. In the filter box, type `player`.
4. Click a request like:

   ```
   https://music.youtube.com/youtubei/v1/player?prettyPrint=false
   ```

5. Copy **all request headers** (esp. `Authorization`, `X-Goog-AuthUser`, `X-Goog-Visitor-Id`, `X-Origin`, **and `Cookie`**).

6. Paste them into a new file at:  
   `youtube/headers_auth.json`

   Example template (see `headers_auth.json.example`):

   ```json
   {
     "Authorization": "SAPISIDHASH ...",
     "X-Goog-AuthUser": "0",
     "X-Goog-Visitor-Id": "XYZ...",
     "X-Origin": "https://music.youtube.com",
     "Cookie": "LOGIN_INFO=...; VISITOR_INFO1_LIVE=..."
   }
   ```

⚠️ **Important**: This file contains your real session data.

- **Never commit it to GitHub.**
- `.gitignore` already prevents it from being uploaded.

---

### 4. Like Songs on YouTube (Python)

1. Install dependencies:

   ```bash
   cd youtube
   python -m venv .venv
   source .venv/bin/activate   # On Windows: .venv\Scripts\activate
   pip install -r requirements.txt
   ```

2. Run the script:

   ```bash
   python main.py
   ```

3. The script will:
   - Load `../spotify/spotify_liked.json`
   - Search each song on YouTube Music
   - Call the YouTube Music API to “like” each one

   It adds a small delay between requests (`0.3s`) to avoid rate limiting.

---

### 5. Results

- Progress prints to the terminal, like:

  ```
  [1] Liked: DUMBO by Travis Scott
  [2] Liked: LOCO by Yeat
  ...
  ```

- Failed matches (e.g. metadata differences) are saved in `unmatched.json` for manual review.

---

## 🔐 Security Notes

- **Never commit your `.env` or `headers_auth.json`** — they contain secrets/cookies.
- Only use this script for your own accounts.
- Use responsibly: this replicates functionality of paid migration tools but depends on scraped APIs. Rate limiting is possible.

---

## 📋 Example Workflow

```bash
# Step 1: Export from Spotify
cd spotify
go run .

# Step 2: Authenticate YouTube with headers
# (create youtube/headers_auth.json)

# Step 3: Like songs on YouTube
cd ../youtube
source .venv/bin/activate
python main.py
```

---

## 📝 License

MIT License © 2025 [Neil Mahajan](https://github.com/neilsmahajan)

---

## Author

Neil Mahajan  
Email: <neilsmahajan@gmail.com>  
Links: https://links.neilsmahajan.com
