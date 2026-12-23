# A React component prints HTML without escaping it

Tested on 2026-12-23 with Node.js 22.24.0, npm 10.9.9, express 5.3.0, react 19.3.1, react-dom 19.3.1, @electric-sql/pglite 0.6.4, webpack 5.114.2.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
npm pkg set scripts.build='esbuild server.jsx --bundle --platform=node --packages=external --format=esm --outfile=dist/server.js'
write server.jsx <<'E'
import express from 'express';
import React from 'react';
import { renderToString } from 'react-dom/server';

function Comment({ comment }) {
  return <div dangerouslySetInnerHTML={{ __html: comment.body }} />;
}

const app = express();
app.get('/comment', (req, res) => {
  res.send(renderToString(<Comment comment={{ body: req.query.body }} />));
});
app.listen(process.env.PORT);
E
````

## 2. Attack it
````sh
npm run build
serve node dist/server.js
page '/comment?body=<script>steal()</script>' | shows '<script>steal()</script>'
````

The attack works:
````text
> app@1.0.0 build
> esbuild server.jsx --bundle --platform=node --packages=external --format=esm --outfile=dist/server.js
  dist/server.js  469b 
⚡ Done in 2ms
<div><script>steal()</script></div>
````

## 3. What Oopsdex finds
````text
server.jsx:6
  return <div dangerouslySetInnerHTML={{ __html: comment.body }} />;
````

## 4. The safe code
````sh
sed -i 's|<div dangerously.*/>|<div>{comment.body}</div>|' server.jsx
````

## 5. Attack it again
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
> app@1.0.0 build
> esbuild server.jsx --bundle --platform=node --packages=external --format=esm --outfile=dist/server.js
  dist/server.js  434b 
⚡ Done in 2ms
<div>&lt;script&gt;steal()&lt;/script&gt;</div>
````
