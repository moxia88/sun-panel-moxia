# Sun-Panel moxia custom (based on v1.3.0)

This is a modified build of the last open-source Sun-Panel release, v1.3.0
(MIT). It is not the closed-source official release and contains no PRO code.

## Added features

1. **Browser bookmark HTML import**
   - Import Chrome / Edge / Brave / Firefox Netscape bookmark HTML from
     Settings → Import/Export, alongside the original Sun-Panel JSON import.
   - Folder hierarchy becomes groups such as `书签栏 / 电子书`.
   - Existing groups with the same title are reused.
   - Same-folder bookmarks can be merged into one card by same title
     (mirror sites such as Z-Library), by same hostname (different pages on
     one site, such as github.com/trending), by either rule (default), or
     not at all. Extra addresses become alternate links named after their
     bookmark titles.
   - Re-importing merges new addresses into an existing matching card and
     skips exact duplicate URLs.
   - `tools/bookmark-converter.html` is a standalone local converter from
     bookmark HTML to `.sun-panel.json`, with a Sun-Panel-style preview,
     leaf-folder grouping by default, the same merge modes, and an
     original-Sun-Panel compatibility mode.

2. **Multiple links on one card**
   - The original primary URL and LAN URL are unchanged.
   - A card can also hold any number of named alternate links, each with an
     optional LAN URL. Example: one Z-Library card with several mirror URLs.
   - Left click opens the primary link. Right click lists every alternate
     link. Cards with alternates show a `+N` badge.
   - Alternate links are included in search and in JSON export/import
     (config version 2; version 1 files still import).

3. **Website icons with third-party fallback**
   - “Get icon” tries the site's declared icons first, then `/favicon.ico`,
     then DuckDuckGo, Google, Yandex and icon.horse favicon services (Bing has no public favicon API). Yandex 1x1 and icon.horse X-Icon-Fallback placeholders for unknown domains are filtered out. A downloadable icon is
     cached in `uploads/` on this server.
   - HTML import prefers the icon embedded in the bookmark file. If there is
     none, public sites use DuckDuckGo's favicon URL directly (so importing
     thousands of bookmarks does not make the server fetch every site); if
     that image fails in the browser it falls back to Google, then to a
     letter avatar.
   - Private/LAN hostnames are never sent to third-party favicon services;
     the browser asks the LAN site for `/favicon.ico` instead.

4. **Note (quick notes)**
   - A Note button in the top-right of the home page opens a drawer with
     multiple notes per user: search, create, edit with autosave, pin,
     copy and delete.
   - Notes are stored in the database, scoped to the logged-in user, and
     are not shown in public visit mode.

5. **Icon colour tools （取色）**
   - Style settings → icon background colour: pick one colour (e.g. white)
     for every icon tile that still uses the default background, plus a
     global opacity slider (0–100%). Title text automatically turns black
     on light backgrounds and white on dark ones.
   - Per icon, the editor has a font colour picker (empty = automatic/
     global), an opacity slider and three colour tools:
     - **自动取色 (auto colour)**: one click sets the tile background to the
       icon's dominant colour.
     - **提取色板 (extract palette)**: samples the icon and shows up to 10
       similar colours to pick from.
     - **吸色管 (eyedropper)**: pick any colour on screen with the
       browser EyeDropper API (falls back to palette extraction where the
       browser does not support it).
   - Low-resolution favicons (16/32 px) are no longer stretched to the full
     tile, so they stay sharp; large icons still fill the tile.

6. **More icon sources**
   - “Get icon” lists every verified candidate (site-declared icons and
     `/favicon.ico` first; DuckDuckGo/Google/Yandex/icon.horse only when the site itself has
     no usable icon) and lets you choose. Broken icons and third-party
     placeholder images are filtered out.
   - Online icon search in the editor: Iconify icon sets
     (icon-sets.iconify.design) and igoutu.cn (Icons8), plus 24 bundled
     common icons that work offline.
     Selected icons are saved locally. Check each icon's own licence;
     Icons8 free use requires attribution.

7. **Managing many bookmarks**
   - In-site search dropdown under the search box (title, description,
     URL, group and alternate links; arrow keys + Enter).
   - Multi-select mode per group with batch delete.
   - Drag groups by long-pressing the group title to reorder them.
   - Long titles clamp to two lines so the grid stays aligned.
   - “图片清理” system app: one-click removal of uploaded images no longer
     referenced by any bookmark, group, avatar, wallpaper, config or note
     (admins also clean orphan files).

8. **Custom search engines**
   - Add/edit/delete search engines with a `%s` URL and optional icon,
     presets included, per user.

9. **Login sessions**
   - Sessions are stored in the database (hashed) with a 30-day sliding
     expiry, so restarting or updating the container no longer logs you out.

10. **Deployment**
    - Host port 5666 → container 3002.
    - Docker Hub image `moxia88/sun-panel-moxia:latest` and GHCR image
      `ghcr.io/moxia88/sun-panel-moxia:latest`, rebuilt by GitHub Actions
      on every push to `main` (`docker-compose.ghcr.yml`).
    - Offline package in Releases: prebuilt frontend, static linux/amd64
      binary and vendored Go dependencies; `Dockerfile.offline` is
      `FROM scratch` and pulls/downloads nothing.
    - Note: `docker pull hslr/sun-panel` is the upstream author's official
      image and does not contain these modifications.

## Run with Docker Compose

```bash
docker compose up -d --build
```

Then open `http://<server>:5666`.

The Dockerfile defaults to DaoCloud base-image mirrors plus npmmirror,
Aliyun Alpine mirrors; Go dependencies are vendored and bindata is pre-generated, so the backend build downloads no Go modules, because the free Xuanyuan Docker Hub
mirror can return `403 Forbidden` when busy. To use another base registry:

```bash
docker compose build --build-arg BASE_IMAGE_PREFIX=public.ecr.aws/docker/library/
docker compose up -d
```

First login (only when the database is empty):

- Username: `admin@sun.cc`
- Password: `12345678`

Change the password immediately after first login. Data is kept in
`./database`, uploaded/cached icons in `./uploads`, config in `./conf`.

## Upgrading an existing v1.3.0 database

Back up `database/`, `uploads/` and `conf/` first. On startup the program
auto-migrates the database and adds the `urls_json` column; existing cards
keep working with their original primary/LAN URLs.


## Fully offline deployment (linux/amd64)

`prebuilt/` contains the built frontend, a static linux/amd64 backend binary
and CA certificates. `Dockerfile.offline` uses `FROM scratch`, so building it
pulls no base image and downloads no dependencies:

```bash
docker compose -f docker-compose.offline.yml up -d --build
```

Then open `http://<server>:5666`. The regular `docker-compose.yml` still
builds everything from source (Go modules vendored; frontend and base images
come from the configured mirrors).

## Later additions (2026-12-31)

- "图片清理" system app: unified one-click cleanup of all unused uploaded
  images. Administrators scan all accounts plus leftover image files in
  `uploads/` with no database record; normal users only their own records.
  Images referenced by bookmarks, groups, avatars, wallpaper/panel/search/
  module config, system settings, notes or notices are kept. The old
  scattered "清理未使用图标" buttons were removed.
- About page trimmed to logo, name, version and check-update; author,
  donate, feedback, QQ group, social links and front-end version removed.
- Custom search engines: add/edit/delete engines (name, search URL with
  `%s`, optional icon), one-click presets (DuckDuckGo, Brave, Yandex,
  Startpage, Yahoo, GitHub, Bilibili, YouTube, Zhihu), restore defaults.
  Saved per user in module config.
- Icon background opacity: global slider in Style settings (default 42%,
  applies to icons using the default tile colour) plus a per-icon opacity
  slider in the icon editor (0% transparent, 100% opaque).
- All remaining external links in the UI removed (About version/check-update
  links, Powered By footers, online icon library link). MIT license and
  copyright notices remain in the source.
- Homepage group drag-sort: long-press a group title and drag to reorder;
  saved immediately. Disabled in public mode and while searching.
- Favicon candidate picker: "Get icon" lists verified site icons first and
  only calls DuckDuckGo/Google/Yandex/icon.horse when the site itself provides none; broken
  or placeholder candidates are filtered out.
- Online icon search in the icon editor with two sources: Iconify icon
  sets (icon-sets.iconify.design, via api.iconify.design) and igoutu.cn
  (Icons8). Picking an icon caches it locally. Keyword helper buttons fill
  the search box from the card's domain prefix, domain or title. Saved
  local icons are listed under the search box (first 24 / total) for
  one-click reuse or deletion. Check each source's license/attribution
  terms before commercial use.
- Icon pixel adjust: per-icon ±20px centred scaling with a fixed outer
  frame, so icons can be fine-tuned without breaking the grid.
- Per-icon font colour, plus server-side dominant-colour/palette
  extraction for cross-origin icons the browser canvas cannot read.
- Auto-fetch site title: leaving the URL field fills an empty title (and
  description) from the page; a "Get title" button refetches on demand.
- Login sessions persist in the database for 30 days (sliding), so
  restarting or updating the container no longer logs everyone out.
- Multi-select management per group: the checkbox button next to a group
  title enters selection mode with select-all / invert / batch delete.
- Icon shape (Style settings): original (unchanged, default), rounded
  square, square, circle, squircle, or custom corner radius 0-50%.
  Non-original shapes clip every icon to the same shape.
- Chrome/Firefox bookmark extensions under tools/ (duplicate-domain
  merge prompt, panel detection/auto-login; Firefox build signed via
  AMO unlisted distribution).
- Icon Fill system app: one click scans cards without an image icon
  (e.g. text-only after a JSON import) and batch-fetches each site's
  favicon (concurrent, per-host de-duplicated), preserving background /
  font colour / scale; failures are listed by title.
- Link Check system app: concurrent probe of every primary/alternate
  link (HEAD, GET fallback, 8s timeout), dead/slow list with status/ms.
- Duplicate cleanup (inside Link Check): same-host (www-normalized)
  duplicate cards merged into the first card's alternate links, tags and
  click counts combined, extras deleted after confirmation.
- Import auto-fill: after a successful JSON/HTML import, missing icons
  are filled in the background with a toast on completion.
- Pinyin search (pinyin-pro): full pinyin and initials match Chinese
  titles/descriptions/tags in site search and homepage filtering;
  pressing `/` focuses the search box (not while typing in an input).
- Frequent group: click_count per card (recordClick on open), homepage
  shows the top-10 clicked as a shortcut group; toggle in Style settings
  (frequentGroupShow, default on). Original groups unchanged.
- Tags: tags_json per card, comma-separated in the editor, shown on the
  card, matched by search, click a tag to filter by it; included in
  JSON export/import.
- Account card (top-left, logged-in only): avatar + display name +
  username, admin badge for role 1; fallback is the initial letter on a
  per-username hash colour so accounts are distinguishable. Clicking it
  opens AppStarter at UserInfo, where the avatar can be uploaded
  (/api/file/uploadImg), set by URL, or cleared via /user/updateInfo
  (headImage); the card updates immediately.

- Performance pass (2027-01-02): SQLite WAL + synchronous=NORMAL +
  busy_timeout + bounded pool, composite indexes via AutoMigrate,
  getListAll aggregate endpoint (homepage 1+N requests -> 2), gzip +
  immutable asset caching, bounded icon-search cache with negative
  caching, shared HTTP transports, worker pools for icon fill/link
  check, log rotation, dead Result/markdown/KaTeX/moment removal,
  lazy pinyin + async low-frequency panels, vendor chunking,
  content-visibility groups, Docker layer/cache rework and
  linux/amd64+arm64 CI. Optional SUN_PANEL_LOW_RESOURCE_MODE=true
  shrinks SQLite cache/pool and icon concurrency. Full report:
  PERFORMANCE_OPTIMIZATION.md.
