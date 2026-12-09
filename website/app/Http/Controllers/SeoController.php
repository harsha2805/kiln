<?php

namespace App\Http\Controllers;

use App\Support\Blog;
use App\Support\Changelog;
use App\Support\Seo;
use Illuminate\Http\Response;

class SeoController extends Controller
{
    /**
     * Every page that answers 200 and should be found by search engines. The
     * redirects (/download, /sponsor, /code-signing) and the release hook stay
     * out. lastmod only where the date is real: the newest release, a post's
     * last check.
     */
    public function sitemap(): Response
    {
        $released = collect(Changelog::entries(null))->firstWhere('iso', '!=', null)['iso'] ?? null;

        $urls = [
            ['loc' => Seo::url('/'), 'lastmod' => $released],
            ['loc' => Seo::url('/blog'), 'lastmod' => Blog::lastUpdated()],
        ];
        foreach (Blog::all() as $post) {
            $urls[] = ['loc' => Seo::url('/blog/'.$post['slug']), 'lastmod' => $post['updated']];
        }
        $urls[] = ['loc' => Seo::url('/changelog'), 'lastmod' => $released];
        $urls[] = ['loc' => Seo::url('/privacy'), 'lastmod' => null];

        return response()
            ->view('sitemap', ['urls' => $urls])
            ->header('Content-Type', 'application/xml; charset=UTF-8');
    }

    /** llms.txt: what kiln is and where everything is, in markdown for AI assistants. */
    public function llms(): Response
    {
        $text = view('llms', ['posts' => Blog::all(), 'release' => SiteController::latest()])->render();

        return $this->text(htmlspecialchars_decode($text, ENT_QUOTES));
    }

    /** llms-full.txt: llms.txt followed by every guide in full. */
    public function llmsFull(): Response
    {
        $text = htmlspecialchars_decode(view('llms', ['posts' => Blog::all(), 'release' => SiteController::latest()])->render(), ENT_QUOTES);
        foreach (Blog::all() as $post) {
            $text .= "\n\n---\n\n".Blog::markdownDocument($post['slug']);
        }

        return $this->text($text);
    }

    private function text(string $text): Response
    {
        return response($text)->header('Content-Type', 'text/plain; charset=UTF-8');
    }
}
