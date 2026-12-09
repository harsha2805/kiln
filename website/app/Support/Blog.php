<?php

namespace App\Support;

use Illuminate\Support\Carbon;
use Illuminate\Support\Facades\Cache;
use Illuminate\Support\Str;

/**
 * The blog: posts are markdown files in resources/blog/<slug>.md, listed here
 * with their metadata. A slug that isn't in POSTS is never read from disk.
 *
 * To add a post: write resources/blog/<slug>.md, add its entry below, and give
 * it a row in ../docs/SEO.md (one primary keyword per post, so posts don't
 * compete with each other in search).
 */
class Blog
{
    public const AUTHOR = 'Harsha';

    /** Bump when the rendering below changes, so cached HTML is rebuilt. */
    private const RENDER = 5;

    /**
     * Newest first. "updated" is the date the facts in the post were last checked.
     *
     * @var array<string, array{title: string, description: string, published: string, updated: string}>
     */
    public const POSTS = [
        'best-local-php-development-environment-windows' => [
            'title' => 'The best local PHP development environment for Windows in 2026',
            'description' => 'kiln, Laravel Herd, Laragon, XAMPP, WampServer, DDEV and WSL2 compared by situation: learning, many PHP versions, Laravel, Apache, teams and AI coding agents.',
            'published' => '2026-12-08',
            'updated' => '2026-12-08',
        ],
        'laravel-on-windows' => [
            'title' => 'How to set up Laravel on Windows in 2026 (without Docker)',
            'description' => 'Four ways to run Laravel on Windows: php.new, Laravel Herd, kiln and Sail with WSL2. What each costs, what it includes, and which to pick for one project or many.',
            'published' => '2026-12-08',
            'updated' => '2026-12-08',
        ],
        'ai-coding-agents-local-php' => [
            'title' => 'Make AI coding agents use your local PHP setup (AGENTS.md)',
            'description' => 'Claude Code, Codex, Cursor and Copilot guess how your PHP project runs on Windows. Tell them with AGENTS.md and CLAUDE.md: what to write, what to keep out of git, and how to keep it current.',
            'published' => '2026-12-08',
            'updated' => '2026-12-08',
        ],
        'local-https-test-domains-windows' => [
            'title' => 'Local .test domains and trusted HTTPS on Windows',
            'description' => 'Make shop.test and every subdomain work on Windows, with HTTPS your browser trusts. Why .test and not .dev, the hosts file, wildcard DNS, mkcert, and the two-switch way.',
            'published' => '2026-12-08',
            'updated' => '2026-12-08',
        ],
        'install-php-windows' => [
            'title' => 'How to install PHP on Windows 11 (and Composer)',
            'description' => 'Install PHP on Windows step by step: the right download, the Visual C++ runtime, php.ini and extensions, PATH, Composer and the built-in server, plus fixes for common errors.',
            'published' => '2026-12-08',
            'updated' => '2026-12-08',
        ],
        'laragon-vs-xampp' => [
            'title' => 'Laragon vs XAMPP vs kiln: which local PHP stack for Windows?',
            'description' => 'Laragon, XAMPP and kiln compared side by side: price and licence, web server, PHP versions per site, .test addresses, HTTPS, admin rights and updates.',
            'published' => '2026-12-08',
            'updated' => '2026-12-08',
        ],
        'laragon-alternatives' => [
            'title' => 'The best Laragon alternatives for Windows in 2026',
            'description' => 'Laragon now needs a paid licence for commercial work. Here are the free and paid alternatives for Windows PHP developers, what each one is good at, and how to move your sites.',
            'published' => '2026-12-08',
            'updated' => '2026-12-08',
        ],
        'xampp-alternatives' => [
            'title' => 'The best XAMPP alternatives for Windows in 2026',
            'description' => 'Outgrown XAMPP? Alternatives for Windows that give every project its own PHP version, a .test address and trusted HTTPS, without editing Apache config by hand.',
            'published' => '2026-12-08',
            'updated' => '2026-12-08',
        ],
        'multiple-php-versions-windows' => [
            'title' => 'How to run multiple PHP versions on Windows (one per project)',
            'description' => 'Run PHP 8.1 to 8.5 side by side on Windows and give each project the version it needs, in the browser and in the terminal. The manual way, and the one-click way.',
            'published' => '2026-12-08',
            'updated' => '2026-12-08',
        ],
    ];

    /**
     * Every post's metadata, newest first.
     *
     * @return list<array{slug: string, title: string, description: string, published: string, updated: string, url: string, date: string}>
     */
    public static function all(): array
    {
        $posts = [];
        foreach (self::POSTS as $slug => $meta) {
            $posts[] = self::meta($slug, $meta);
        }
        usort($posts, fn ($a, $b) => strcmp($b['published'], $a['published']));

        return $posts;
    }

    /**
     * One post with its rendered body, or null for a slug that isn't listed.
     *
     * @return array{slug: string, title: string, description: string, published: string, updated: string, url: string, date: string, html: string, minutes: int, faq: list<array{q: string, a: string}>}|null
     */
    public static function find(string $slug): ?array
    {
        $markdown = self::markdown($slug);
        if ($markdown === null) {
            return null;
        }
        $path = resource_path("blog/{$slug}.md");

        // Rendering is the slow part and only changes with the file.
        $rendered = Cache::rememberForever('blog-html:'.self::RENDER.":{$slug}:".filemtime($path), fn () => [
            'html' => self::tables(self::headingIds(Str::markdown($markdown, ['allow_unsafe_links' => false]))),
            'minutes' => max(1, (int) round(str_word_count(strip_tags($markdown)) / 230)),
            'faq' => self::faq($markdown),
        ]);

        return self::meta($slug, self::POSTS[$slug]) + $rendered;
    }

    /** A listed post's markdown source, or null. */
    public static function markdown(string $slug): ?string
    {
        if (! array_key_exists($slug, self::POSTS)) {
            return null;
        }
        $path = resource_path("blog/{$slug}.md");

        return is_file($path) ? str_replace("\r\n", "\n", (string) file_get_contents($path)) : null;
    }

    /** A post as a standalone markdown document (for /blog/<slug>.md and llms-full.txt). */
    public static function markdownDocument(string $slug): ?string
    {
        $markdown = self::markdown($slug);
        if ($markdown === null) {
            return null;
        }
        $meta = self::POSTS[$slug];

        return implode("\n", [
            '# '.$meta['title'],
            '',
            'Source: '.Seo::url('/blog/'.$slug).'  ',
            'By '.self::AUTHOR.' (maker of kiln). Published '.$meta['published'].', facts checked '.$meta['updated'].'.',
            '',
            trim($markdown),
            '',
        ]);
    }

    /**
     * The questions under a post's "## Frequently asked questions" heading:
     * each "### Question" and the plain text of its answer, for FAQPage data.
     *
     * @return list<array{q: string, a: string}>
     */
    public static function faq(string $markdown): array
    {
        if (! preg_match('/^## Frequently asked questions\s*$(.*?)(?=^## |\z)/msi', $markdown, $section)) {
            return [];
        }
        preg_match_all('/^### +(.+?)\s*$(.*?)(?=^### |\z)/ms', $section[1], $items, PREG_SET_ORDER);

        return array_values(array_filter(array_map(fn ($m) => [
            'q' => trim(html_entity_decode(strip_tags(Str::inlineMarkdown(trim($m[1]))), ENT_QUOTES)),
            'a' => trim(preg_replace('/\s+/', ' ', html_entity_decode(strip_tags(Str::markdown(trim($m[2])))))),
        ], $items), fn ($f) => $f['q'] !== '' && $f['a'] !== ''));
    }

    /** The newest "updated" date of any post (for the sitemap and feed). */
    public static function lastUpdated(): ?string
    {
        $dates = array_column(self::POSTS, 'updated');
        rsort($dates);

        return $dates[0] ?? null;
    }

    private static function meta(string $slug, array $meta): array
    {
        return ['slug' => $slug] + $meta + [
            'url' => route('blog.post', $slug),
            'date' => Carbon::parse($meta['published'])->format('F j, Y'),
        ];
    }

    /** Wide comparison tables scroll sideways on small screens instead of widening the page. */
    private static function tables(string $html): string
    {
        return str_replace(['<table>', '</table>'], ['<div class="table-wrap" tabindex="0" role="region" aria-label="Comparison table"><table>', '</table></div>'], $html);
    }

    /** Gives every h2 an id, so sections can be linked to (#pricing). */
    private static function headingIds(string $html): string
    {
        $seen = [];

        return (string) preg_replace_callback('/<h2>(.*?)<\/h2>/s', function ($m) use (&$seen) {
            $id = Str::slug(html_entity_decode(strip_tags($m[1])));
            $id = $id === '' ? 'section' : $id;
            $seen[$id] = ($seen[$id] ?? 0) + 1;
            if ($seen[$id] > 1) {
                $id .= '-'.$seen[$id];
            }

            return "<h2 id=\"{$id}\">{$m[1]}</h2>";
        }, $html);
    }
}
