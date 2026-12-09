<?php

namespace App\Support;

use App\Http\Controllers\SiteController;

/**
 * Absolute URLs and structured data for search engines. URLs are built from
 * APP_URL (https://kiln.holostack.in), not from the request, so canonical
 * links, the sitemap and the feed never point at http:// or another host name.
 */
class Seo
{
    /** IndexNow key; public/<key>.txt must contain exactly this (php artisan seo:indexnow). */
    public const INDEXNOW_KEY = '15c484a890ef781220b6d5c773586840';

    public static function url(string $path = '/'): string
    {
        $path = '/'.ltrim($path, '/');

        return rtrim((string) config('app.url'), '/').($path === '/' ? '/' : $path);
    }

    /** The canonical URL of the current page (no query string). */
    public static function canonical(): string
    {
        return self::url(request()->path());
    }

    /** JSON for a <script type="application/ld+json">, safe inside HTML. */
    public static function json(array $data): string
    {
        return json_encode($data, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE | JSON_HEX_TAG | JSON_HEX_AMP);
    }

    public static function publisher(): array
    {
        return [
            '@type' => 'Organization',
            '@id' => self::url('/').'#publisher',
            'name' => 'HoloStack',
            'url' => 'https://holostack.in',
            'logo' => self::url('/img/icon.png'),
        ];
    }

    /**
     * The home page's graph: the site, its publisher and the app. No ratings or
     * reviews: there are none to cite, and invented ones break Google's rules.
     */
    public static function home(?array $release): array
    {
        $app = [
            '@type' => 'SoftwareApplication',
            '@id' => self::url('/').'#app',
            'name' => 'kiln',
            'description' => 'Local nginx, PHP and MySQL for Windows: every project folder is served at name.test, on its own PHP version, over trusted HTTPS.',
            'url' => self::url('/'),
            'applicationCategory' => 'DeveloperApplication',
            'applicationSubCategory' => 'Local web development environment',
            'operatingSystem' => 'Windows 10, Windows 11',
            'image' => self::url('/img/dashboard-light.png'),
            'screenshot' => self::url('/img/dashboard-light.png'),
            'isAccessibleForFree' => true,
            'license' => SiteController::REPO.'/blob/main/LICENSE',
            'offers' => ['@type' => 'Offer', 'price' => '0', 'priceCurrency' => 'USD'],
            'publisher' => ['@id' => self::url('/').'#publisher'],
            'sameAs' => [SiteController::REPO],
        ];
        if ($release) {
            $app['softwareVersion'] = $release['version'];
            $app['downloadUrl'] = self::url('/download');
            $app['releaseNotes'] = self::url('/changelog');
        }

        return [
            '@context' => 'https://schema.org',
            '@graph' => [
                [
                    '@type' => 'WebSite',
                    '@id' => self::url('/').'#website',
                    'name' => 'kiln',
                    'url' => self::url('/'),
                    'publisher' => ['@id' => self::url('/').'#publisher'],
                ],
                self::publisher(),
                $app,
                self::faqPage(self::homeFaq(), self::url('/').'#faq'),
            ],
        ];
    }

    public static function post(array $post): array
    {
        $url = self::url('/blog/'.$post['slug']);

        return [
            '@context' => 'https://schema.org',
            '@graph' => [
                [
                    '@type' => 'BlogPosting',
                    '@id' => $url.'#post',
                    'headline' => $post['title'],
                    'description' => $post['description'],
                    'url' => $url,
                    'mainEntityOfPage' => $url,
                    'datePublished' => $post['published'],
                    'dateModified' => $post['updated'],
                    'image' => self::url('/img/dashboard-light.png'),
                    'author' => ['@type' => 'Person', 'name' => Blog::AUTHOR, 'url' => 'https://holostack.in'],
                    'publisher' => self::publisher(),
                    'about' => ['@id' => self::url('/').'#app'],
                ],
                [
                    '@type' => 'BreadcrumbList',
                    'itemListElement' => [
                        ['@type' => 'ListItem', 'position' => 1, 'name' => 'kiln', 'item' => self::url('/')],
                        ['@type' => 'ListItem', 'position' => 2, 'name' => 'Blog', 'item' => self::url('/blog')],
                        ['@type' => 'ListItem', 'position' => 3, 'name' => $post['title'], 'item' => $url],
                    ],
                ],
                ...($post['faq'] ? [self::faqPage($post['faq'], $url.'#faq')] : []),
            ],
        ];
    }

    /**
     * FAQPage data. Only for questions shown on the page itself, word for word:
     * search engines and AI assistants quote these answers.
     *
     * @param  list<array{q: string, a: string}>  $faq
     */
    public static function faqPage(array $faq, string $id): array
    {
        return [
            '@type' => 'FAQPage',
            '@id' => $id,
            'mainEntity' => array_map(fn ($f) => [
                '@type' => 'Question',
                'name' => $f['q'],
                'acceptedAnswer' => ['@type' => 'Answer', 'text' => $f['a']],
            ], $faq),
        ];
    }

    /**
     * The home page's questions, shown in its FAQ section and in its FAQPage
     * data. Keep them true to the current release.
     *
     * @return list<array{q: string, a: string}>
     */
    public static function homeFaq(): array
    {
        return [
            ['q' => 'What is kiln?', 'a' => 'kiln is a free, open-source local web development environment for Windows 10 and 11. It runs nginx, PHP and MySQL, serves every folder in www at name.test, gives each site its own PHP version, and adds HTTPS that Windows trusts.'],
            ['q' => 'Is kiln free?', 'a' => 'Yes, for any use, including commercial and client work. kiln is open source under the Apache License 2.0, with no paid tier, no account and no telemetry. It is kept going by GitHub Sponsors.'],
            ['q' => 'Is kiln an alternative to Laragon and XAMPP?', 'a' => 'Yes. Like Laragon, every folder in www becomes a .test site automatically. Unlike XAMPP, several PHP versions run side by side and each site picks one. kiln can run alongside both while you try it, and picks other ports if 80 and 3306 are taken.'],
            ['q' => 'Which PHP versions does kiln support?', 'a' => 'PHP 8.1, 8.2, 8.3, 8.4 and 8.5, installed side by side. Each site uses the version you pick, and php and composer in a terminal follow the site you are in.'],
            ['q' => 'Does kiln need administrator rights?', 'a' => 'Not to install: it installs for your Windows account. Turning on .test addresses asks for administrator approval once, and turning on HTTPS asks Windows once to trust kiln\'s certificate authority. If another PHP is on the system PATH, putting kiln\'s php first asks for approval once too.'],
            ['q' => 'Does kiln support Apache and .htaccess?', 'a' => 'No. kiln runs nginx, so .htaccess files are not read. Laravel, Symfony and WordPress work as they are because requests fall back to index.php, but custom Apache rewrite rules need converting to nginx.'],
            ['q' => 'Which databases does kiln include?', 'a' => 'MySQL, with a generated password, and phpMyAdmin already logged in. Microsoft\'s SQL Server drivers for PHP install with one command. PostgreSQL and Redis are not included.'],
            ['q' => 'Can I change how kiln looks?', 'a' => 'Yes. Settings → Appearance picks light, dark or follow Windows, an accent colour, and compact, comfortable or spacious rows, and can hide pages and columns you do not use.'],
        ];
    }
}
