@extends('layout')

@section('title', 'Blog · kiln: local PHP development on Windows')
@section('description', 'Guides to local PHP development on Windows: Laragon and XAMPP alternatives, running several PHP versions side by side, .test addresses and HTTPS.')

@push('head')
<script type="application/ld+json">{!! \App\Support\Seo::json([
    '@context' => 'https://schema.org',
    '@type' => 'Blog',
    'name' => 'kiln blog',
    'url' => \App\Support\Seo::url('/blog'),
    'publisher' => \App\Support\Seo::publisher(),
    'blogPost' => array_map(fn ($p) => [
        '@type' => 'BlogPosting',
        'headline' => $p['title'],
        'url' => \App\Support\Seo::url('/blog/'.$p['slug']),
        'datePublished' => $p['published'],
        'dateModified' => $p['updated'],
    ], $posts),
]) !!}</script>
@endpush

@section('content')
<section class="band">
  <div class="wrap narrow">
    <h1>Blog</h1>
    <p class="lede">Local PHP development on Windows: choosing a stack, running several PHP versions, and getting
      <code>.test</code> addresses and HTTPS to work everywhere.</p>
    <ol class="post-list">
      @foreach ($posts as $post)
        <li>
          <article>
            <h2><a href="{{ $post['url'] }}">{{ $post['title'] }}</a></h2>
            <p>{{ $post['description'] }}</p>
            <p class="fine"><time datetime="{{ $post['published'] }}">{{ $post['date'] }}</time></p>
          </article>
        </li>
      @endforeach
    </ol>
  </div>
</section>
@endsection
