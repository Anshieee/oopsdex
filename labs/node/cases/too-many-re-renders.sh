entry=js/react/too-many-re-renders

cause() {
  npm pkg set scripts.build='esbuild server.jsx --bundle --platform=node --packages=external --format=esm --outfile=dist/server.js'
  write server.jsx <<'E'
  import express from 'express';
  import React, { useState } from 'react';
  import { renderToString } from 'react-dom/server';

  function Cart() {
    const [count, setCount] = useState(0);
    return <button onClick={setCount(count + 1)}>Shoes: {count}</button>;
  }

  const app = express();
  app.get('/', (req, res) => res.send(renderToString(<Cart />)));
  app.listen(process.env.PORT);
E
}

try() {
  npm run build
  serve node dist/server.js
  page / --fail-with-body -o page.html || { grep -m 1 -A 3 '^Error' server.log; return 1; }
  cat page.html
}

fix() {
  sed -i 's/onClick={setCount(count + 1)}/onClick={() => setCount(count + 1)}/' server.jsx
}
