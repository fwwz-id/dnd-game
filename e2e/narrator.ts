// Stands between the game and the real AI service. It holds the key, counts what the test spends, and stops at a limit.
import http from 'node:http';

const MOST_REQUESTS = 60, MOST_DOLLARS = 0.03;
// SumoPod's price for deepseek-v4.1-flash-1214 on 27 December 2026, in dollars per token.
const IN = 0.15e-6, OUT = 0.6e-6;

export async function meter(url: string, key: string) {
  const spent = { requests: 0, dollars: 0, refused: 0 };
  const server = http.createServer(async (req, res) => {
    const body = JSON.parse(Buffer.concat(await req.toArray()).toString());
    if (spent.requests >= MOST_REQUESTS || spent.dollars >= MOST_DOLLARS) {
      spent.refused++;
      return res.writeHead(402).end('The test has spent its budget.');
    }
    spent.requests++;
    let text = '';
    try {
      const answer = await fetch(url.replace(/\/$/, '') + req.url, {
        method: 'POST', headers: { 'Content-Type': 'application/json', Authorization: 'Bearer ' + key },
        body: JSON.stringify({ ...body, stream_options: { include_usage: true } }),
      });
      res.writeHead(answer.status, { 'Content-Type': 'text/event-stream' });
      const read = new TextDecoder();
      for await (const part of answer.body!) { text += read.decode(part, { stream: true }); res.write(part); }
      res.end();
    } catch { res.destroy(); }
    // Without a bill, guess on the high side from the length.
    const bill = (name: string) => Number(text.match(new RegExp(`"${name}":\\s*(\\d+)`))?.[1]);
    spent.dollars += (bill('prompt_tokens') || JSON.stringify(body).length / 2) * IN + (bill('completion_tokens') || text.length / 2) * OUT;
  });
  await new Promise<void>(done => server.listen(0, '127.0.0.1', done));
  return { spent, url: `http://127.0.0.1:${(server.address() as { port: number }).port}`, close: () => { server.closeAllConnections(); server.close(); } };
}
