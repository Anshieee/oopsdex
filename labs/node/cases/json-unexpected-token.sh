entry=js/json-unexpected-token

cause() {
  write server.js <<'E'
  import express from 'express';

  const app = express();
  app.get('/api/prices', (req, res) => res.json({ shoes: 50 }));
  app.listen(process.env.PORT);
E
  write prices.js <<'E'
  // The address is wrong, so Express answers with an error page in HTML.
  const response = await fetch(`http://127.0.0.1:${process.env.PORT}/prices`);
  console.log(await response.json());
E
}

try() {
  serve node server.js
  node prices.js
}

fix() {
  sed -i 's|/prices`|/api/prices`|' prices.js
}
