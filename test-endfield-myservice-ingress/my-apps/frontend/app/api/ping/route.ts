export async function GET() {
  const base = process.env.BACKEND_URL ?? "http://api.localhost";

  const res = await fetch(`${base}/ping`, {
    cache: "no-store",
  });

  const text = await res.text();

  return new Response(text, {
    status: res.status,
    headers: { "Content-Type": "text/plain" },
  });
}
