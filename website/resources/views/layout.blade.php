<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="color-scheme" content="light dark">
<title>@yield('title', 'kiln: local nginx, PHP and MySQL for Windows')</title>
<meta name="description" content="@yield('description', 'kiln runs nginx, PHP and MySQL for every project folder on Windows, with per-site PHP versions, .test addresses, trusted HTTPS and AI guides for coding agents. Free and open source.')">
<meta name="robots" content="index, follow, max-image-preview:large">
<meta name="theme-color" content="#F3F0EA" media="(prefers-color-scheme: light)">
<meta name="theme-color" content="#1B1B19" media="(prefers-color-scheme: dark)">
<link rel="icon" href="{{ asset('favicon.ico') }}">
<link rel="apple-touch-icon" href="{{ asset('img/icon.png') }}">
<link rel="stylesheet" href="{{ asset('css/site.css') }}?v={{ filemtime(public_path('css/site.css')) }}">
<link rel="canonical" href="{{ \App\Support\Seo::canonical() }}">
<link rel="alternate" type="application/atom+xml" title="kiln blog" href="{{ \App\Support\Seo::url('/blog/feed.xml') }}">
<meta property="og:type" content="@yield('og_type', 'website')">
<meta property="og:site_name" content="kiln">
<meta property="og:locale" content="en_US">
<meta property="og:title" content="@yield('title', 'kiln: local nginx, PHP and MySQL for Windows')">
<meta property="og:description" content="@yield('description', 'Local nginx, PHP and MySQL for Windows. Free and open source.')">
<meta property="og:image" content="{{ \App\Support\Seo::url('/img/dashboard-light.png') }}">
<meta property="og:image:width" content="2000">
<meta property="og:image:height" content="960">
<meta property="og:image:alt" content="The kiln dashboard: sites with their .test addresses and PHP versions">
<meta property="og:url" content="{{ \App\Support\Seo::canonical() }}">
<meta name="twitter:card" content="summary_large_image">
<meta name="twitter:title" content="@yield('title', 'kiln: local nginx, PHP and MySQL for Windows')">
<meta name="twitter:description" content="@yield('description', 'Local nginx, PHP and MySQL for Windows. Free and open source.')">
@if (config('services.search_verification.google'))
<meta name="google-site-verification" content="{{ config('services.search_verification.google') }}">
@endif
@if (config('services.search_verification.bing'))
<meta name="msvalidate.01" content="{{ config('services.search_verification.bing') }}">
@endif
@stack('head')
</head>
<body>
<a class="skip" href="#main">Skip to content</a>
<header class="top">
  <div class="wrap top-row">
    <a class="brand" href="{{ route('home') }}"><img src="{{ asset('img/icon.png') }}" alt="" width="28" height="28"> kiln</a>
    <nav class="nav" aria-label="Main">
      <a href="{{ route('home') }}#features">Features</a>
      <a href="{{ route('blog') }}" @if(request()->routeIs('blog*')) aria-current="page" @endif>Blog</a>
      <a href="{{ route('changelog') }}" @if(request()->routeIs('changelog')) aria-current="page" @endif>Changelog</a>
      <a href="{{ \App\Http\Controllers\SiteController::REPO }}">GitHub</a>
      <a class="nav-sponsor" href="{{ route('sponsor') }}">Sponsor</a>
    </nav>
  </div>
</header>

<main id="main">
@yield('content')
</main>

<footer class="foot">
  <div class="wrap foot-row">
    <p>kiln is free and open source under the <a href="{{ \App\Http\Controllers\SiteController::REPO }}/blob/main/LICENSE">Apache License 2.0</a>,
      by Harsha (<a href="https://holostack.in">HoloStack</a>). It downloads unmodified nginx, PHP and MySQL from their publishers.</p>
    <p><a href="{{ \App\Http\Controllers\SiteController::REPO }}">Source</a> · <a href="{{ route('changelog') }}">Changelog</a> ·
      <a href="{{ route('blog') }}">Blog</a> ·
      <a href="{{ route('privacy') }}">Privacy</a> ·
      <a href="{{ route('sponsor') }}">Sponsor</a> · <a href="https://holostack.in">HoloStack</a></p>
  </div>
</footer>
</body>
</html>
