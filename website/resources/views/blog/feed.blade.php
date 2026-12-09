{!! '<'.'?xml version="1.0" encoding="UTF-8"?'.'>' !!}
<feed xmlns="http://www.w3.org/2005/Atom">
  <title>kiln blog</title>
  <subtitle>Local PHP development on Windows</subtitle>
  <id>{{ \App\Support\Seo::url('/blog') }}</id>
  <link rel="alternate" type="text/html" href="{{ \App\Support\Seo::url('/blog') }}"/>
  <link rel="self" type="application/atom+xml" href="{{ \App\Support\Seo::url('/blog/feed.xml') }}"/>
  <updated>{{ $updated ? $updated.'T00:00:00Z' : now()->toAtomString() }}</updated>
  <author><name>{{ \App\Support\Blog::AUTHOR }}</name><uri>https://holostack.in</uri></author>
  <icon>{{ \App\Support\Seo::url('/img/icon.png') }}</icon>
@foreach ($posts as $post)
  <entry>
    <title>{{ $post['title'] }}</title>
    <id>{{ \App\Support\Seo::url('/blog/'.$post['slug']) }}</id>
    <link rel="alternate" type="text/html" href="{{ \App\Support\Seo::url('/blog/'.$post['slug']) }}"/>
    <published>{{ $post['published'] }}T00:00:00Z</published>
    <updated>{{ $post['updated'] }}T00:00:00Z</updated>
    <summary>{{ $post['description'] }}</summary>
  </entry>
@endforeach
</feed>
