import json
import time

from ytmusicapi import YTMusic

ytmusic = YTMusic("headers_auth.json")

with open("../spotify/spotify_liked.json", "r", encoding="utf-8") as f:
    tracks = json.load(f)

print(f"Loaded {len(tracks)} tracks from spotify_liked.json")

success, failed = 0, []

for i, track in enumerate(tracks, 1):
    query = f"{track['title']} {track['artist']}"
    results = ytmusic.search(query, filter="songs")

    if not results:
        print(f"[{i}] Not found: {query}")
        failed.append(track)
        continue

    video_id = results[0]["videoId"]
    ytmusic.rate_song(video_id, "LIKE")
    print(f"[{i}] Liked: {track['title']} by {track['artist']}")

    success += 1
    time.sleep(0.3)

print(f"\nFinished! {success} liked, {len(failed)} failed")
