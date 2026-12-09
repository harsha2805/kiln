<?php

namespace App\Http\Controllers;

use App\Support\Blog;
use Illuminate\Http\Response;
use Illuminate\View\View;

class BlogController extends Controller
{
    public function index(): View
    {
        return view('blog.index', ['posts' => Blog::all()]);
    }

    public function show(string $slug): View
    {
        $post = Blog::find($slug);
        abort_if($post === null, 404);

        $others = array_values(array_filter(Blog::all(), fn ($p) => $p['slug'] !== $slug));

        return view('blog.post', ['post' => $post, 'others' => $others]);
    }

    /** The post's markdown, for AI assistants and anyone who wants the plain text. */
    public function markdown(string $slug): Response
    {
        $text = Blog::markdownDocument($slug);
        abort_if($text === null, 404);

        return response($text)
            ->header('Content-Type', 'text/markdown; charset=UTF-8')
            ->header('Link', '<'.\App\Support\Seo::url('/blog/'.$slug).'>; rel="canonical"');
    }

    /** Atom feed of the posts, for feed readers and aggregators. */
    public function feed(): Response
    {
        return response()
            ->view('blog.feed', ['posts' => Blog::all(), 'updated' => Blog::lastUpdated()])
            ->header('Content-Type', 'application/atom+xml; charset=UTF-8');
    }
}
