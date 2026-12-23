# A PHP page prints a visitor's input without escaping it

Tested on 2026-12-23 with Laravel 13.49.0, PHP 8.3.6.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
# Plain PHP, without Laravel.
write public/search.php <<'E'
<p>You searched for: <?= $_GET['q'] ?? '' ?></p>
<input name="q" value="<?= $_GET['q'] ?? '' ?>">
E
````

## 2. Attack it
````sh
serve php -S "127.0.0.1:$PORT" -t public
# Search for: "><script>steal()</script>
page '/search.php?q="><script>steal()</script>' --globoff | shows '<script>steal()</script>'
````

The attack works:
````text
<p>You searched for: "><script>steal()</script></p>
<input name="q" value=""><script>steal()</script>">
````

## 3. What Oopsdex finds
````text
public/search.php:1
  <p>You searched for: <?= $_GET['q'] ?? '' ?></p>
public/search.php:2
  <input name="q" value="<?= $_GET['q'] ?? '' ?>">
````

## 4. The safe code
````sh
sed -i "s/\$_GET\['q'\] ?? ''/htmlspecialchars(&)/" public/search.php
````

## 5. Attack it again
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
<p>You searched for: &quot;&gt;&lt;script&gt;steal()&lt;/script&gt;</p>
<input name="q" value="&quot;&gt;&lt;script&gt;steal()&lt;/script&gt;">
````
