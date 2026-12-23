# React's first render differs from the HTML of the server

Tested on 2026-12-23 with Node.js 26.15.0, npm 11.21.3, express 5.3.0, react 19.3.1, react-dom 19.3.1, @electric-sql/pglite 0.6.4, webpack 5.114.2.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
npm install --save-dev jsdom
npm pkg set scripts.build='esbuild open.jsx --bundle --platform=node --packages=external --format=esm --outfile=dist/open.js'
write src/Width.jsx <<'E'
import React from 'react';

export function Width() {
  const width = typeof window === 'undefined' ? 0 : window.innerWidth;
  return <p>Your window: {width}</p>;
}
E
write open.jsx <<'E'
import { JSDOM } from 'jsdom';
import React from 'react';
import { renderToString } from 'react-dom/server';
import { Width } from './src/Width.jsx';

// The server makes the HTML. A browser (jsdom) opens it, and React takes over.
const { window } = new JSDOM(`<div id="root">${renderToString(<Width />)}</div>`);
Object.assign(globalThis, { window, document: window.document });
const { hydrateRoot } = await import('react-dom/client');
const root = window.document.getElementById('root');
hydrateRoot(root, <Width />, {
  onRecoverableError(error) {
    console.error(String(error));
    process.exitCode = 1;
  },
});
setTimeout(() => {
  console.log(root.innerHTML);
  process.exit();
}, 1000);
E
````

## 2. Run the app
````sh
npm run build
node dist/open.js
````

It fails with the real error:
````text
> app@1.0.0 build
> esbuild open.jsx --bundle --platform=node --packages=external --format=esm --outfile=dist/open.js
  dist/open.js  913b 
⚡ Done in 3ms
Error: Hydration failed because the server rendered text didn't match the client. As a result this tree will be regenerated on the client. This can happen if a SSR-ed Client Component used:
- A server/client branch `if (typeof window !== 'undefined')`.
- Variable input such as `Date.now()` or `Math.random()` which changes each time it's called.
- Date formatting in a user's locale which doesn't match the server.
- External changing data without sending a snapshot of it along with the HTML.
- Invalid HTML tag nesting.
It can also happen if the client has a browser extension installed which messes with the HTML before React loaded.
https://react.dev/link/hydration-mismatch
  <Width>
    <p>
+     1024
-     0
<p>Your window: 1024</p>
````

## 3. What Oopsdex says
````text
❌ React's first render differs from the HTML of the server
   Hydration failed because the server rendered text didn't match the client. As a result this tree will be regenerated on the client. This can happen if a SSR-ed …
````

## 4. Apply the fix
````sh
write src/Width.jsx <<'E'
import React, { useEffect, useState } from 'react';

export function Width() {
  const [width, setWidth] = useState(0);
  useEffect(() => setWidth(window.innerWidth), []);
  return <p>Your window: {width}</p>;
}
E
````

## 5. Run it again
The error is gone:
````text
> app@1.0.0 build
> esbuild open.jsx --bundle --platform=node --packages=external --format=esm --outfile=dist/open.js
  dist/open.js  960b 
⚡ Done in 3ms
<p>Your window: <!-- -->1024</p>
````
