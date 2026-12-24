---
title: JavaScript puts a variable into the page as HTML (XSS)
files:
  - '*.js'
  - '*.mjs'
  - '*.jsx'
  - '*.ts'
  - '*.tsx'
  - '*.vue'
  - '*.html'
match:
  - '\.(inner|outer)HTML\s*\+?=\s*(`[^`]*\$\{|("[^"]*"|''[^'']*'')\s*\+\s*[a-zA-Z_$]|[a-zA-Z_$][\w$.]*\s*(;|\+|$))'
  - '\.insertAdjacentHTML\(\s*[^,]+,\s*(`[^`]*\$\{|("[^"]*"|''[^'']*'')\s*\+\s*[a-zA-Z_$]|[a-zA-Z_$][\w$.]*\s*[)+])'
  - '\bdocument\.write(ln)?\(\s*(`[^`]*\$\{|("[^"]*"|''[^'']*'')\s*\+\s*[a-zA-Z_$]|[a-zA-Z_$][\w$.]*\s*[)+])'
except:
  - '(?i)(sanitize|purify|escape)'
  - 'HTML\s*=\s*(null|undefined|[\w$.]+\.innerHTML)\s*;?\s*$'
unsafe:
  - 'list.innerHTML = `<li>${name}</li>`;'
  - 'list.innerHTML += "<li>" + name + "</li>";'
  - 'box.innerHTML = message;'
  - 'list.insertAdjacentHTML("beforeend", `<li>${name}</li>`);'
  - 'document.write("<h1>" + title + "</h1>");'
safe:
  - 'list.textContent = name;'
  - 'list.innerHTML = "";'
  - 'list.innerHTML = "<li>Loading...</li>";'
  - 'box.innerHTML = DOMPurify.sanitize(message);'
  - 'copy.innerHTML = box.innerHTML;'
links: https://developer.mozilla.org/en-US/docs/Web/API/Element/innerHTML
---

## Risk
If a visitor can write the text, they can add code that runs in other people's
browsers. This is called cross-site scripting (XSS).

## Fix
1. If it's only text, use `textContent`. The browser then never reads it as HTML:
   `list.textContent = name;`
2. To add an element, create it and put the text inside:
   ```js
   const item = document.createElement("li");
   item.textContent = name;
   list.append(item);
   ```
3. If it must be HTML, clean it first, for example with DOMPurify:
   `box.innerHTML = DOMPurify.sanitize(message);`
