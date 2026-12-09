@extends('layout')

@section('title', $post['title'])
@section('description', $post['description'])
@section('og_type', 'article')

@push('head')
<meta property="article:published_time" content="{{ $post['published'] }}">
<meta property="article:modified_time" content="{{ $post['updated'] }}">
<meta property="article:author" content="{{ \App\Support\Blog::AUTHOR }}">
<link rel="alternate" type="text/markdown" title="This guide as markdown" href="{{ \App\Support\Seo::url('/blog/'.$post['slug'].'.md') }}">
<script type="application/ld+json">{!! \App\Support\Seo::json(\App\Support\Seo::post($post)) !!}</script>
@endpush

@section('content')
<article class="band post">
  <div class="wrap narrow">
    <nav class="crumbs" aria-label="Breadcrumb">
      <a href="{{ route('home') }}">kiln</a> <span aria-hidden="true">/</span>
      <a href="{{ route('blog') }}">Blog</a>
    </nav>
    <h1>{{ $post['title'] }}</h1>
    <p class="post-meta">
      By {{ \App\Support\Blog::AUTHOR }}, who makes kiln ·
      <time datetime="{{ $post['published'] }}">{{ $post['date'] }}</time>
      @if ($post['updated'] !== $post['published'])
        · Checked <time datetime="{{ $post['updated'] }}">{{ \Illuminate\Support\Carbon::parse($post['updated'])->format('F j, Y') }}</time>
      @endif
      · {{ $post['minutes'] }} min read
    </p>

    <div class="post-body">
      {!! $post['html'] !!}
    </div>

    <aside class="post-cta">
      <div>
        <h2>Try kiln</h2>
        <p>Free and open source, for Windows 10 and 11. It installs for your account without an admin prompt and runs
          next to whatever stack you have now.</p>
      </div>
      <a class="btn primary" href="{{ route('download') }}">Download kiln</a>
    </aside>

    @if ($others)
      <nav class="post-more" aria-labelledby="more-title">
        <h2 id="more-title">More guides</h2>
        <ul>
          @foreach ($others as $other)
            <li><a href="{{ $other['url'] }}">{{ $other['title'] }}</a></li>
          @endforeach
        </ul>
      </nav>
    @endif
  </div>
</article>
@endsection
