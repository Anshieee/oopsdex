---
title: React's first render differs from the HTML of the server
match:
  - 'Hydration failed because the server rendered (HTML|text) didn''t match the client'
  - 'Hydration failed because the initial UI does not match'
  - 'Minified React error #418'
example:
  - 'Error: Hydration failed because the server rendered HTML didn''t match the client.'
  - 'Error: Hydration failed because the initial UI does not match what was rendered on the server.'
  - 'Error: Minified React error #418; visit https://react.dev/errors/418 for the full message'
links:
  - https://react.dev/reference/react-dom/client/hydrateRoot
  - https://nextjs.org/docs/messages/react-hydration-error
---

## Cause
The server sends finished HTML, and React in the browser must render exactly the same
the first time. Something differs, for example the time, a random number, or a value
that only the browser has, like `window` or `localStorage`.

## Fix
1. Render the same as the server first, and read browser values afterwards:
   ```jsx
   const [width, setWidth] = useState(0);
   useEffect(() => setWidth(window.innerWidth), []);
   ```
2. Check the HTML. A `<div>` or another `<p>` inside a `<p>` isn't allowed. The
   browser moves it, so React finds something else.
3. In Next.js, you can leave out the server for one component. This works only in a
   file with `'use client'`:
   ```jsx
   const Map = dynamic(() => import('./Map'), { ssr: false });
   ```
4. If only one text must differ, like the time, add `suppressHydrationWarning` to its
   element. React then keeps the text of the server.
5. Try a private window. Browser extensions can change the page too.
