<?php

namespace Tests\Feature;

use App\Support\Blog;
use Illuminate\Support\Facades\Http;
use Tests\TestCase;

class SeoTest extends TestCase
{
    protected function setUp(): void
    {
        parent::setUp();
        config(['app.url' => 'https://kiln.holostack.in']);
        // GitHub is down for these tests: pages must not depend on it.
        Http::fake(['*' => Http::response('down', 500)]);
    }

    /** The JSON-LD blocks of a page, decoded. */
    private function jsonLd(string $html): array
    {
        preg_match_all('#<script type="application/ld\+json">(.*?)</script>#s', $html, $m);

        return array_map(function ($json) {
            $data = json_decode($json, true);
            $this->assertIsArray($data, 'JSON-LD parses: '.$json);

            return $data;
        }, $m[1]);
    }

    public function test_every_listed_post_has_a_file_and_renders(): void
    {
        foreach (array_keys(Blog::POSTS) as $slug) {
            $this->assertFileExists(resource_path("blog/$slug.md"));
            $html = $this->get("/blog/$slug")->assertOk()
                ->assertSee('<link rel="canonical" href="https://kiln.holostack.in/blog/'.$slug.'">', false)
                ->assertSee('<meta property="og:type" content="article">', false)
                ->assertSee('Disclosure')
                ->getContent();
            $this->assertSame(1, substr_count($html, '<h1'), "$slug has one h1");
            $this->assertMatchesRegularExpression('/<h2 id="[a-z0-9-]+">/', $html, "$slug's sections can be linked to");

            $graph = $this->jsonLd($html)[0]['@graph'];
            $this->assertSame('BlogPosting', $graph[0]['@type']);
            $this->assertSame(Blog::POSTS[$slug]['title'], $graph[0]['headline']);
            $this->assertSame('BreadcrumbList', $graph[1]['@type']);
        }
    }

    public function test_post_titles_and_descriptions_fit_search_results(): void
    {
        foreach (Blog::POSTS as $slug => $post) {
            $this->assertLessThanOrEqual(70, mb_strlen($post['title']), "$slug title");
            $this->assertLessThanOrEqual(200, mb_strlen($post['description']), "$slug description");
        }
    }

    public function test_internal_links_in_posts_point_at_real_pages(): void
    {
        foreach (array_keys(Blog::POSTS) as $slug) {
            preg_match_all('/\]\((\/[^)\s]*)\)/', file_get_contents(resource_path("blog/$slug.md")), $m);
            foreach (array_unique($m[1]) as $path) {
                $status = $this->get($path)->getStatusCode();
                $this->assertContains($status, [200, 302], "$slug links to $path ($status)");
            }
        }
    }

    public function test_unknown_posts_are_404(): void
    {
        $this->get('/blog/no-such-post')->assertNotFound();
        $this->get('/blog/..%2F..%2F.env')->assertNotFound();
        $this->get('/blog/Laragon-Alternatives')->assertNotFound();
    }

    public function test_blog_index_lists_every_post(): void
    {
        $response = $this->get('/blog')->assertOk();
        foreach (Blog::all() as $post) {
            $response->assertSee($post['title'])->assertSee(route('blog.post', $post['slug']), false);
        }
        $this->assertSame('Blog', $this->jsonLd($response->getContent())[0]['@type']);
    }

    public function test_sitemap_lists_pages_and_posts_but_not_redirects(): void
    {
        $response = $this->get('/sitemap.xml')->assertOk();
        $this->assertStringStartsWith('application/xml', $response->headers->get('Content-Type'));
        $xml = simplexml_load_string($response->getContent());
        $this->assertNotFalse($xml, 'the sitemap is valid XML');

        $locs = [];
        foreach ($xml->url as $url) {
            $locs[] = (string) $url->loc;
        }
        foreach (['/', '/blog', '/changelog', '/privacy'] as $path) {
            $this->assertContains('https://kiln.holostack.in'.($path === '/' ? '/' : $path), $locs);
        }
        foreach (array_keys(Blog::POSTS) as $slug) {
            $this->assertContains("https://kiln.holostack.in/blog/$slug", $locs);
        }
        foreach ($locs as $loc) {
            $this->assertStringNotContainsString('/download', $loc);
            $this->assertStringNotContainsString('/sponsor', $loc);
            $this->assertStringNotContainsString('/hooks', $loc);
        }
    }

    public function test_feed_is_valid_atom(): void
    {
        $response = $this->get('/blog/feed.xml')->assertOk();
        $this->assertStringStartsWith('application/atom+xml', $response->headers->get('Content-Type'));
        $xml = simplexml_load_string($response->getContent());
        $this->assertNotFalse($xml);
        $this->assertCount(count(Blog::POSTS), $xml->entry);
    }

    public function test_robots_txt_points_at_the_sitemap(): void
    {
        $this->assertStringContainsString('Sitemap: https://kiln.holostack.in/sitemap.xml', file_get_contents(public_path('robots.txt')));
    }

    public function test_home_has_software_structured_data_and_links_the_guides(): void
    {
        $html = $this->get('/')->assertOk()
            ->assertSee('<link rel="canonical" href="https://kiln.holostack.in/">', false)
            ->assertSee(route('blog.post', 'laragon-alternatives'), false)
            ->assertSee(route('blog.post', 'xampp-alternatives'), false)
            ->getContent();
        $graph = collect($this->jsonLd($html)[0]['@graph'])->keyBy('@type');
        $app = $graph['SoftwareApplication'];
        $this->assertSame('kiln', $app['name']);
        $this->assertSame('0', $app['offers']['price']);
        $this->assertArrayNotHasKey('aggregateRating', $app, 'no invented ratings');
        $this->assertArrayHasKey('WebSite', $graph->all());
        $this->assertArrayHasKey('Organization', $graph->all());
    }

    public function test_canonical_ignores_the_query_string_and_request_host(): void
    {
        $this->get('http://127.0.0.1/changelog?utm_source=x')
            ->assertSee('<link rel="canonical" href="https://kiln.holostack.in/changelog">', false);
    }

    public function test_every_post_has_faq_structured_data_matching_the_page(): void
    {
        foreach (array_keys(Blog::POSTS) as $slug) {
            $html = $this->get("/blog/$slug")->getContent();
            $faq = collect($this->jsonLd($html)[0]['@graph'])->firstWhere('@type', 'FAQPage');
            $this->assertNotNull($faq, "$slug has a FAQ section");
            $this->assertGreaterThanOrEqual(3, count($faq['mainEntity']), $slug);
            foreach ($faq['mainEntity'] as $q) {
                $this->assertDoesNotMatchRegularExpression('/&(quot|amp|lt|gt|#0?39);/', $q['name'].' '.$q['acceptedAnswer']['text'], "$slug: no HTML entities");
                $this->assertStringContainsString(e($q['name']), $html, "$slug: the question is on the page");
            }
        }
    }

    public function test_home_faq_is_on_the_page_and_in_its_data(): void
    {
        $html = $this->get('/')->getContent();
        $faq = collect($this->jsonLd($html)[0]['@graph'])->firstWhere('@type', 'FAQPage');
        $this->assertCount(count(\App\Support\Seo::homeFaq()), $faq['mainEntity']);
        foreach (\App\Support\Seo::homeFaq() as $item) {
            $this->assertStringContainsString(e($item['q']), $html);
        }
    }

    public function test_llms_txt_lists_every_guide_as_markdown(): void
    {
        $response = $this->get('/llms.txt')->assertOk();
        $this->assertStringStartsWith('text/plain', $response->headers->get('Content-Type'));
        $text = $response->getContent();
        $this->assertStringStartsWith('# kiln', $text);
        $this->assertStringNotContainsString('&#039;', $text, 'plain text, not HTML-escaped');
        foreach (array_keys(Blog::POSTS) as $slug) {
            $this->assertStringContainsString("https://kiln.holostack.in/blog/$slug.md", $text);
        }

        $full = $this->get('/llms-full.txt')->assertOk()->getContent();
        foreach (Blog::POSTS as $post) {
            $this->assertStringContainsString('# '.$post['title'], $full);
        }
    }

    public function test_posts_are_available_as_markdown(): void
    {
        $response = $this->get('/blog/laravel-on-windows.md')->assertOk();
        $this->assertStringStartsWith('text/markdown', $response->headers->get('Content-Type'));
        $this->assertStringStartsWith('# How to set up Laravel on Windows', $response->getContent());
        $this->assertStringContainsString('rel="canonical"', $response->headers->get('Link'));
        $this->get('/blog/no-such-post.md')->assertNotFound();
        $this->get('/blog/laravel-on-windows')->assertSee('/blog/laravel-on-windows.md', false);
    }

    public function test_robots_welcomes_ai_crawlers_and_indexnow_key_is_served(): void
    {
        $robots = file_get_contents(public_path('robots.txt'));
        foreach (['GPTBot', 'OAI-SearchBot', 'ClaudeBot', 'PerplexityBot', 'Google-Extended'] as $bot) {
            $this->assertStringContainsString("User-agent: $bot", $robots);
        }
        $this->assertStringNotContainsString('Disallow: /', $robots);
        $this->assertSame(\App\Support\Seo::INDEXNOW_KEY, file_get_contents(public_path(\App\Support\Seo::INDEXNOW_KEY.'.txt')));
    }

    public function test_new_pages_set_no_cookies_and_can_be_cached(): void
    {
        foreach (['/blog', '/blog/laragon-alternatives', '/sitemap.xml', '/blog/feed.xml', '/llms.txt', '/blog/laragon-alternatives.md'] as $page) {
            $response = $this->get($page)->assertOk();
            $this->assertSame([], $response->headers->getCookies(), "$page sets a cookie");
            $this->assertStringContainsString('max-age=300', (string) $response->headers->get('Cache-Control'), $page);
        }
    }
}
