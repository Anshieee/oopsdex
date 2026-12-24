---
title: A PHP page prints a visitor's input without escaping it (XSS)
files: '*.php'
match:
  - '(\becho|\bprint|<\?=)\s*\(?\s*\$_(GET|POST|REQUEST|COOKIE)\[[^\]]*\]\s*([;.,)]|\?\?|\?>)'
  - '(\becho|\bprint|<\?=)[^;]*\.\s*\$_(GET|POST|REQUEST|COOKIE)\[[^\]]*\]\s*([;.,]|\?>)'
  - '(\becho|\bprint|<\?=)\s*\(?\s*"([^"\\]|\\.)*\$_(GET|POST|REQUEST|COOKIE)\['
  - '(\becho|\bprint|<\?=)\s*\(?\s*\$_SERVER\[[''"]PHP_SELF[''"]\]'
except: '(htmlspecialchars|htmlentities)\('
unsafe:
  - '<p>Hello <?php echo $_GET["name"]; ?></p>'
  - '<input name="q" value="<?= $_GET[''q''] ?? '''' ?>">'
  - 'echo "<p>Hello " . $_POST["name"] . "</p>";'
  - 'echo "<p>Hello {$_GET[''name'']}</p>";'
  - '<form method="post" action="<?php echo $_SERVER["PHP_SELF"]; ?>">'
safe:
  - '<p>Hello <?php echo htmlspecialchars($_GET["name"]); ?></p>'
  - '<?= htmlspecialchars("Hello " . $_GET["name"], ENT_QUOTES) ?>'
  - 'echo (int) $_GET["page"];'
  - 'echo $_GET["tab"] === "home" ? "active" : "";'
  - 'echo $labels[$_GET["tab"]];'
  - '$name = $_GET["name"];'
links: https://www.php.net/manual/en/function.htmlspecialchars.php
---

## Risk
An attacker can put a `<script>` in a link to your page. It runs in the browser of
everybody who opens the link, and could act in their name or steal what they see.
This is called cross-site scripting (XSS).

## Fix
1. Escape the value where you print it. The browser then shows the text and never runs
   it: `<?= htmlspecialchars($_GET["name"] ?? "") ?>`
2. Inside an HTML attribute, also put quotes around it:
   `<input value="<?= htmlspecialchars($_GET["name"] ?? "") ?>">`
3. If it must be a number, convert it: `<?= (int) $_GET["page"] ?>`
4. For a form that sends to its own page, leave out `action`. You don't need
   `$_SERVER["PHP_SELF"]`, which visitors can change too.
