# Website and SEO follow-up

A running checklist for kiln.holostack.in: what's done, what's waiting on someone, and when to look again. The
plan and the reasons behind it are in [SEO.md](SEO.md); product ideas are in [IDEAS.md](IDEAS.md). Tick items off
here and add the date.

## Done

- 2026-12-09: blog (9 guides), sitemap, `llms.txt`, Atom feed, structured data and IndexNow key deployed. All
  live checks passed (see the "Live check" list below).
- 2026-12-09: sitemap submitted in Google Search Console. It first showed "Couldn't fetch" with no "Last read"
  date; the file itself is valid and answers 200 to Googlebot's user agent.
- 2026-12-09: IndexNow pinged with all 13 URLs (answer 202, accepted).
- 2026-12-09: GitHub repository website link fixed (it still pointed at the dead `devstack.holostack.in`), topics
  added (`xampp-alternative`, `laravel`, `dev-environment`, `php-development`), README links the guides.

## Waiting on Harsha (only you can do these)

- [ ] **Search Console, sitemap:** URL Inspection → paste `https://kiln.holostack.in/sitemap.xml` → Test live URL.
      If it passes, wait; "Couldn't fetch" clears on its own. If it fails, ask the host to whitelist Googlebot
      (Imunify360 / ModSecurity). Still failing after 3 days with a passing live test: remove and resubmit.
- [ ] **Search Console, request indexing** (about 10 a day), in this order: laragon-alternatives,
      xampp-alternatives, laragon-vs-xampp, best-local-php-development-environment-windows, /blog, then the other
      five posts.
- [ ] **Bing Webmaster Tools:** https://www.bing.com/webmasters → Import from Google Search Console, then check the
      sitemap shows there.
- [ ] **AlternativeTo:** list kiln as an alternative to Laragon, XAMPP, WampServer and Laravel Herd.
- [ ] **dev.to / Hashnode:** cross-post "Laragon alternatives" and "Laragon vs XAMPP" with the canonical URL set to
      the kiln.holostack.in original.
- [ ] **Communities**, spaced out, within each one's rules: r/PHP, r/laravel, r/webdev, Laracasts forum, Laravel
      News link submission, Show HN. Claude can draft each post.

## Next check: around 2026-12-23

- [ ] Search Console → **Pages**: how many of the 13 URLs are indexed? "Discovered – currently not indexed" is
      normal in the first weeks.
- [ ] Search Console → **Performance**: which queries show kiln, and which posts get impressions but no clicks
      (rewrite those titles and descriptions).
- [ ] Bing Webmaster Tools: indexed pages and any crawl errors.
- [ ] Ask ChatGPT, Perplexity and Copilot "best Laragon alternative for Windows" and note whether kiln appears.

## Website work to pick up (Claude can build these)

- [ ] **Refresh the screenshots** (`website/public/img/dashboard-*`): the hero image and the social preview still
      show the app from before 2.1.0.
- [ ] **`/docs` pages** from the README sections (install, PHP versions, HTTPS, CLI, troubleshooting). See
      "Biggest remaining on-site step" in SEO.md.
- [ ] **New posts as features ship**: one post per distinct question (backlog in SEO.md).
- [ ] **Quarterly:** re-check every competitor claim in the comparison posts and bump `updated` in
      `website/app/Support/Blog.php`. Next: 2027-03.

## Product issues found along the way

- [ ] **kiln's PHP has no CA bundle.** `curl.cainfo` and `openssl.cafile` are unset in the generated `php.ini`, so
      any outgoing HTTPS call from PHP (Laravel's `Http::`, Guzzle, `file_get_contents('https://...')`) fails with
      "cURL error 60: unable to get local issuer certificate". Found running `php artisan seo:indexnow`. Laragon
      ships a `cacert.pem` for this. Fix idea: ship or download Mozilla's CA bundle (curl.se/ca/cacert.pem) and set
      both settings for every PHP version, merged with kiln's own local CA if sites call each other over HTTPS.
      Until then, run the IndexNow command with Git's bundle:
      `php -d curl.cainfo="D:\Git\mingw64\etc\ssl\certs\ca-bundle.crt" artisan seo:indexnow`
- [ ] Top product ideas from the competitor comparison (details in IDEAS.md): `kiln import` from Laragon/XAMPP,
      new site from a template with database auto-create, Xdebug switch per PHP version.
