# SEO map for kiln.holostack.in

What each page is meant to rank for, how pages link to each other, and what's left to do off the site. The running
checklist (what's done, what's pending, next check date) is [FOLLOW-UP.md](FOLLOW-UP.md). Keep one
**primary keyword per page**: two pages chasing the same query compete with each other and both rank worse.

Last reviewed: 2026-12-08 (kiln 2.1.0).

## Who we're reaching

From [PRODUCT.md](../PRODUCT.md): Windows PHP developers, mainly Laragon and XAMPP users who want a PHP version per
site, `.test` addresses and HTTPS; agency developers with projects on several PHP versions; developers working with
AI coding agents; newcomers setting up their first local PHP stack.

The searches they make fall into three groups:

| Intent | Example searches | Where they land |
|---|---|---|
| Switching tools | laragon alternative, xampp alternative, laragon vs xampp, is laragon free | Comparison posts |
| Solving a problem | multiple php versions windows, local https .test windows, php version per project | How-to posts |
| Already know kiln | kiln php, kiln windows, kiln holostack | Home, changelog |

## Keyword map

| Page | Primary keyword | Secondary keywords | Intent | Angle that keeps it distinct |
|---|---|---|---|---|
| `/` | kiln (brand) | nginx php mysql windows, kiln php, free laragon alternative | Product | What kiln is, download, FAQ |
| `/blog/best-local-php-development-environment-windows` | best local php development environment windows | local php server windows, php dev environment windows, best xampp laragon alternative | Choosing | Pick by situation (learning, many versions, Laravel, Apache, teams, AI agents) |
| `/blog/laravel-on-windows` | laravel windows setup | laravel on windows without docker, install laravel windows, herd vs sail | How-to / choosing | php.new vs Herd vs kiln vs Sail |
| `/blog/ai-coding-agents-local-php` | agents.md php | claude code php windows, cursor wrong php version, AGENTS.md laravel | How-to | Unique to kiln: what agents get wrong and how AGENTS.md fixes it |
| `/blog/local-https-test-domains-windows` | local https windows | .test domain windows, hosts file wildcard, mkcert windows, .dev redirects to https | How-to | Manual (hosts, NRPT, mkcert) then kiln |
| `/blog/install-php-windows` | install php windows | install php windows 11, php path windows, vcruntime140 php, composer windows | How-to (top of funnel) | Plain PHP steps; kiln as the next step |
| `/blog/laragon-alternatives` | laragon alternative | laragon alternatives, is laragon free, laragon license, laragon paid, migrate from laragon | Switching | Laragon's licence change; how to move sites |
| `/blog/xampp-alternatives` | xampp alternative | xampp alternative windows, better than xampp, xampp multiple php versions | Switching | XAMPP's one PHP per install, manual vhosts, no trusted HTTPS |
| `/blog/laragon-vs-xampp` | laragon vs xampp | xampp vs laragon, laragon or xampp | Comparing | Head-to-head table, short answer first |
| `/blog/multiple-php-versions-windows` | multiple php versions windows | switch php version windows, php version per project, php-cgi nginx windows | How-to | Full manual method, then kiln |
| `/blog` | (none: hub) | php windows guides | Hub | Lists the posts |
| `/changelog` | kiln changelog | kiln release notes | Brand | |
| `/privacy` | (none) | | Trust | |

Not indexed on purpose: `/download`, `/download/portable`, `/sponsor`, `/code-signing` (redirects) and
`/hooks/release` (POST only). They're left out of the sitemap.

## Internal links

Every post links to the download, to the blog hub, and to every other post (the "More guides" list under each
post). On top of that:

| From | To | Anchor text |
|---|---|---|
| Home ("Coming from Laragon or XAMPP?") | laragon-alternatives, xampp-alternatives, laragon-vs-xampp | Post titles |
| Header and footer, every page | `/blog` | Blog |
| laragon-alternatives | xampp-alternatives | XAMPP alternatives |
| xampp-alternatives | laragon-alternatives | Laragon alternatives |
| laragon-vs-xampp | laragon-alternatives, xampp-alternatives | Laragon alternatives, XAMPP alternatives |
| multiple-php-versions-windows | `/`, laragon-alternatives, xampp-alternatives | kiln, Laragon alternatives, XAMPP alternatives |
| best-local-php-development-environment-windows | multiple-php-versions, laravel-on-windows, ai-coding-agents, install-php | Post titles in context |
| install-php-windows | multiple-php-versions, best-local-php | Running multiple PHP versions, the best local PHP environments |
| Home ("Guides for PHP on Windows") | laravel-on-windows, ai-coding-agents-local-php, local-https-test-domains-windows | Post titles |

`tests/Feature/SeoTest.php` checks that every internal link in a post answers.

## Technical SEO (in place)

- `/sitemap.xml`: every indexable page, with `lastmod` only where the date is real (newest release, post check date).
- `robots.txt`: allows everything and points at the sitemap.
- Canonical URLs built from `APP_URL`, so `http://`, other host names and `?utm_` links all point at one URL.
- Structured data (JSON-LD): `SoftwareApplication` + `WebSite` + `Organization` on the home page; `BlogPosting` +
  `BreadcrumbList` on posts; `Blog` on the hub. **No ratings or reviews**: there are none to cite, and invented ones
  break Google's rules.
- Open Graph and Twitter cards on every page (`og:type` article on posts, with published and modified times).
- Atom feed at `/blog/feed.xml`, linked from every page's `<head>`.
- `/llms.txt` (generated: facts, the home FAQ, every guide) and `/llms-full.txt` (every guide in full), for AI
  assistants. Each post is also served as markdown at `/blog/<slug>.md`, linked from the post's `<head>`.
- `robots.txt` names the AI crawlers (GPTBot, OAI-SearchBot, ClaudeBot, PerplexityBot, Google-Extended and others)
  and allows them, so nobody wonders whether the site opts out.
- FAQPage data on the home page and on every post, generated from the visible "Frequently asked questions"
  section, so the two can't drift apart.
- IndexNow: `php artisan seo:indexnow` tells Bing and the other IndexNow engines about every page (key file in
  `public/`).
- No analytics and no cookies, as the privacy page promises. Use Search Console for numbers.

## Being cited by AI assistants

ChatGPT search, Copilot, Perplexity, Claude and Google's AI Overviews answer from pages they can crawl, quote and
trust. What we do for each:

| What they need | What we do |
|---|---|
| Access | robots.txt allows every AI crawler; pages are plain server-rendered HTML; `/llms.txt` and `.md` copies give clean text. |
| A quotable answer | Every post opens with an "In short" paragraph that answers the title on its own, and ends with a FAQ whose answers stand alone. |
| Specific, checkable facts | Prices, versions and dates, each linked to its source, with a "checked on" date. Assistants prefer passages with concrete numbers. |
| A clear entity | The home FAQ and llms.txt say what kiln is, who makes it, what it costs and its limits, in the same words everywhere. |
| Fresh pages | `updated` dates feed the sitemap, feed and `dateModified`; IndexNow pings Bing after each deploy. |
| Mentions elsewhere | The biggest factor we don't control on-site. Assistants lean on Reddit, GitHub, Stack Overflow, dev.to and YouTube. See the off-site list below. |

To check progress, ask ChatGPT, Perplexity, Copilot and Google (AI Mode) monthly: "best Laragon alternative",
"XAMPP alternative for Windows", "run multiple PHP versions on Windows", "best local PHP environment Windows",
and note whether kiln or kiln.holostack.in is named or cited.

## After each deploy

1. `website\deploy.ps1`, upload and extract the zip.
2. Ping IndexNow, from `website\`: `$env:APP_URL="https://kiln.holostack.in"; php artisan seo:indexnow`
   (the command refuses a non-https APP_URL, so it never sends localhost URLs).
3. In Search Console, request indexing for new posts (URL Inspection → Request indexing).

## Off-site: what to do next

In order of payoff:

1. **Verify the site in [Google Search Console](https://search.google.com/search-console) and
   [Bing Webmaster Tools](https://www.bing.com/webmasters)**, then submit `https://kiln.holostack.in/sitemap.xml` in
   both. Verify with a DNS TXT record, or put the meta tag value in `GOOGLE_SITE_VERIFICATION` /
   `BING_SITE_VERIFICATION` in `website\.env.production` (it's created once, so add those lines by hand) and deploy.
   Bing's index also powers Copilot and other AI search tools.
2. **List kiln on [AlternativeTo](https://alternativeto.net/)** as an alternative to Laragon, XAMPP, WampServer and
   Laravel Herd. People searching "laragon alternative" land there.
3. **GitHub repository:** add topics (`laragon-alternative`, `xampp-alternative`, `php`, `nginx`, `mysql`, `windows`,
   `local-development`, `dev-environment`) and set the website field to `https://kiln.holostack.in`. Link the blog
   from the README.
4. **Communities, one at a time and within each one's self-promotion rules:** r/PHP, r/laravel, r/webdev, r/Windows
   (a "Show" post with what's different, not an ad), Laracasts forum, Laravel News link submission, a Show HN.
5. **Cross-post** the comparison posts to dev.to and Hashnode with the canonical URL set to the original, so the
   copies send authority back instead of competing.
6. **Directories:** Product Hunt launch, Softpedia, MajorGeeks, Chocolatey/winget/Scoop packages (each listing is a
   link and a way to install).

## Keeping posts honest (and ranking)

- Competitor prices and features change. **Re-check every comparison each quarter**, then bump the post's
  `updated` date in `app/Support/Blog.php` (it feeds `dateModified`, the sitemap and the feed).
- Every claim about another tool links to that tool's own page. If a claim can't be checked, leave it out or say
  "not verified" rather than guess: wrong claims about competitors get called out and cost trust.
- Each post opens with the disclosure that the author makes kiln, and states kiln's limits (nginx only, Windows
  only, MySQL only, not code-signed).

## Biggest remaining on-site step: documentation pages

Laragon and Herd rank and get cited for their `/docs` pages (laragon.org/docs, herd.laravel.com/docs showed up in
our own research searches). kiln's equivalent lives in the README on GitHub. Turning its sections into indexable
pages (`/docs/test-addresses`, `/docs/https`, `/docs/php-in-terminals`, `/docs/ai-guide`, `/docs/cli`) would give
search engines and assistants a canonical answer for every "how does kiln …" question. Same markdown approach as
the blog; keep the README as the source or generate one from the other so they can't drift.

## Post backlog

Each with its own primary keyword, not covered by an existing page:

| Working title | Primary keyword | Notes |
|---|---|---|
| WampServer alternatives | wampserver alternative | wampserver.com refused automated reads on 2026-12-08; check its facts from a browser first |
| WordPress locally on Windows | install wordpress locally windows | Best after the "new site from a template" feature ([IDEAS.md](IDEAS.md) #2) |
| Laravel Herd alternatives for Windows | herd alternative windows | Facts in hand (free vs Pro, admin setup); keep the tone fair |
| Xdebug on Windows | xdebug windows php | After the Xdebug switch ([IDEAS.md](IDEAS.md) #3) |
| Move from Laragon to kiln | migrate from laragon | After `kiln import` ([IDEAS.md](IDEAS.md) #1); today it's a section of laragon-alternatives |
| MySQL on Windows without the installer | mysql windows zip install | Plain steps, then kiln |
| Convert .htaccess rules to nginx | htaccess to nginx | Answers the main objection from Apache users |

## Adding a post

1. Write `website/resources/blog/<slug>.md` (no front matter). Open with an **In short:** paragraph that answers the
   title by itself, add the disclosure if kiln is compared, and end with `## Frequently asked questions` and one
   `### Question` per item (it becomes FAQPage data; tests require at least three).
2. Add `<slug>` to `Blog::POSTS` in `website/app/Support/Blog.php` with title (at most 70 characters), description
   (at most 200), published and updated dates.
3. Add a row to the keyword map above, and link to it from at least one related post.
4. `php artisan test`, then deploy (`website\deploy.ps1`).
