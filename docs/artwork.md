# Expansion backgrounds

Full-window art is downloaded on demand from the fixed official Blizzard/NetEase media URLs in native_icons.go and cached locally. No copyrighted game art is included in the repository or installer. The Forever, Era and Titan images are official game/article imagery rather than guaranteed matching Battle.net backgrounds. Network failures use a solid fallback; future checks retry. Source byte availability and Windows appearance require manual validation.

Override any profile by saving a JPEG or PNG in C:\GamingTools\Artwork using the ID retail, forever, mop, anniversary, era or titan, e.g. forever.jpg. Images are limited to 24 MiB and 16 megapixels. Restart to reload. Settings can disable the artwork. No background service runs after closure.

Official sources: Blizzard Midnight expansion information, Forever launch article, Mists of Pandaria Classic launch, Burning Crusade Classic Anniversary launch, Classic new player guide, and NetEase Titan Reforged phase 5 announcement.

## Artwork policy

Use official publisher-provided game artwork, wallpapers or official in-game screenshots only for built-in backgrounds. Do not generate replacement images using AI or use unverified fan artwork. If the official media cannot be loaded, keep the solid fallback. Local overrides are user-supplied.

Publisher pages:
- https://news.blizzard.com/en-us/article/24229031/midnight-expansion-information-wrapped-up
- https://news.blizzard.com/en-us/article/24315820/world-of-warcraft-forever-now-live
- https://news.blizzard.com/en-us/article/24224134/mists-of-pandaria-classic-now-live
- https://news.blizzard.com/en-us/article/24242436/wow-burning-crusade-classic-anniversary-edition-now-live
- https://news.blizzard.com/en-gb/article/23317716/taking-your-first-steps-in-world-of-warcraft-classic
- https://wow.blizzard.cn/news/trr/20260724/43039_1308957.html

0.13.5: Midnight and Forever have additional official publisher media fallbacks. If downloads fail, Details reports HTTP/network/format errors and the active home page retries at most once per 30 seconds. Local JPEG/PNG overrides remain available; no AI assets are used.

0.13.8: Settings > Фон из файла imports a local JPG/PNG for the currently selected game. The validated file is copied to Artwork/<profile>.user and takes priority over cached web art. It is not uploaded or distributed. The network timeout is 45 seconds per attempt; no recurring network timer is added.

0.13.9: automatic publisher downloads are saved as Artwork/<profile>.download.png or .download.jpg, and loaded locally on subsequent starts. Legacy .cache files still work. Only the selected profile is requested, avoiding bulk downloads while playing. 60-second request cap and 15-second no-data timeout. Official Midnight source: https://news.blizzard.com/en-us/article/24229031/midnight-expansion-information-wrapped-up (1920×1080 links).

0.13.11: setup creates Artwork, first startup queues missing profiles, active profile first. Windows WinINet fallback uses configured Internet proxy, with HTTPS and certificate checks, no cookies/authentication/redirects. Original images still require network access once or a local copy. Blizzard website terms do not grant unrestricted redistribution rights, so the public installer does not bundle official art without permission. Only one decoded active frame is retained.
