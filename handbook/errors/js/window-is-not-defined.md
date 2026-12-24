---
title: The code uses the browser, but runs on the server
match: 'ReferenceError: (window|document|localStorage|sessionStorage) is not defined'
example:
  - 'ReferenceError: window is not defined'
  - 'ReferenceError: document is not defined'
  - 'ReferenceError: localStorage is not defined'
links:
  - https://nextjs.org/docs/app/guides/lazy-loading
  - https://react.dev/reference/react/useEffect
---

## Cause
`window`, `document` and `localStorage` exist only in the browser. Here, Node.js runs the
code. Next.js, Nuxt and similar tools create each page on the server first, also for
components with `"use client"`.

## Fix
1. In React, use it inside `useEffect` or a click handler. They run only in the browser:
   ```js
   useEffect(() => {
     setTheme(localStorage.getItem("theme"));
   }, []);
   ```
2. If a package needs the browser as soon as it's imported, like a map, load it only
   there. In Next.js, in a file with `"use client"`:
   `const Map = dynamic(() => import("./Map"), { ssr: false });`
3. Outside of components, check first: `if (typeof window !== "undefined") { ... }`
   Don't use this check to show something different in a component. At first, the page
   from the server and the one in the browser must be the same.
4. A plain Node.js script has no page. If you need one, use a package like `jsdom`.
