---
title: JavaScript changes an element that isn't on the page
match: 'Cannot set properties of null \(setting '
example:
  - 'TypeError: Cannot set properties of null (setting ''innerHTML'')'
  - 'TypeError: Cannot set properties of null (setting ''textContent'')'
links:
  - https://developer.mozilla.org/en-US/docs/Web/API/Document/getElementById
  - https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Elements/script#defer
---

## Cause
`document.getElementById("total")` found no element with this id, so it returned `null`.
Then the code tried to change something on `null`. The id is wrong, or the script ran
before the browser had read that part of the page.

If your code has no page, like on a server, a search probably found nothing. Check the
value before you change it: `if (!user) return`

## Fix
1. Compare the id in the script with the id in the HTML, letter by letter. `Total` and
   `total` are different. `querySelector` also needs a `#`: `querySelector("#total")`
2. If the script is in the `<head>`, let it wait until the page is there:
   `<script defer src="app.js"></script>`
3. `defer` doesn't work for code that is directly in the HTML. Move that `<script>` to the
   end, just before `</body>`.
4. If the script runs on several pages, and only some have the element, check first:
   ```js
   const total = document.getElementById("total");
   if (total) total.textContent = "50 €";
   ```

Use step 4 only if the element may really be missing. If it should be there, the check
hides the mistake, and the page just stays empty.
