entry=security/js/react/unescaped-html

unsafe() {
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
}

works() {
  npm run build
  serve node dist/server.js
  page '/comment?body=Nice+shoes' | shows '<div>Nice shoes</div>'
}

attack() {
  npm run build
  serve node dist/server.js
  page '/comment?body=<script>steal()</script>' | shows '<script>steal()</script>'
}

safe() {
  sed -i 's|<div dangerously.*/>|<div>{comment.body}</div>|' server.jsx
}
