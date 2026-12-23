entry=js/react/hydration-failed

cause() {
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
}

try() {
  npm run build
  node dist/open.js
}

fix() {
  write src/Width.jsx <<'E'
  import React, { useEffect, useState } from 'react';

  export function Width() {
    const [width, setWidth] = useState(0);
    useEffect(() => setWidth(window.innerWidth), []);
    return <p>Your window: {width}</p>;
  }
E
}
