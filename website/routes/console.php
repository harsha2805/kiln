<?php

use App\Support\Blog;
use App\Support\Seo;
use Illuminate\Foundation\Inspiring;
use Illuminate\Support\Facades\Artisan;
use Illuminate\Support\Facades\Http;

Artisan::command('inspire', function () {
    $this->comment(Inspiring::quote());
})->purpose('Display an inspiring quote');

/*
 * IndexNow tells Bing, Yandex, Seznam and Naver at once that pages changed, so a new
 * post is crawled within hours instead of weeks (Bing's index also feeds Copilot
 * and other AI search). The key is public by design: it's served at /<key>.txt to
 * prove the site sent the ping. Run after a deploy: php artisan seo:indexnow
 */
Artisan::command('seo:indexnow {--dry-run : list the URLs without sending them}', function () {
    $key = Seo::INDEXNOW_KEY;
    if (! is_file(public_path("$key.txt"))) {
        $this->error("public/$key.txt is missing; IndexNow can't verify the site.");

        return 1;
    }
    if (! str_starts_with(Seo::url('/'), 'https://') && ! $this->option('dry-run')) {
        $this->error('APP_URL is '.Seo::url('/').'. Run it as: $env:APP_URL="https://kiln.holostack.in"; php artisan seo:indexnow');

        return 1;
    }
    $urls = array_merge(
        [Seo::url('/'), Seo::url('/blog'), Seo::url('/changelog'), Seo::url('/llms.txt')],
        array_map(fn ($p) => Seo::url('/blog/'.$p['slug']), Blog::all()),
    );
    $this->line(implode("\n", $urls));
    if ($this->option('dry-run')) {
        return 0;
    }
    $host = parse_url(Seo::url('/'), PHP_URL_HOST);
    $response = Http::timeout(15)->post('https://api.indexnow.org/indexnow', [
        'host' => $host,
        'key' => $key,
        'keyLocation' => Seo::url("/$key.txt"),
        'urlList' => $urls,
    ]);
    // 200 and 202 both mean accepted; 202 while the key is still being checked.
    if (in_array($response->status(), [200, 202], true)) {
        $this->info(count($urls).' URLs sent to IndexNow ('.$response->status().').');

        return 0;
    }
    $this->error('IndexNow answered '.$response->status().': '.$response->body());

    return 1;
})->purpose('Tell IndexNow search engines (Bing and others) that the site changed');
