export const dynamic = "force-dynamic";

type Pong = {
  id: number;
  message: string;
};

async function getBase() {
  return process.env.BACKEND_URL ?? "http://api.localhost";
}

async function getPing(base: string) {
  const res = await fetch(`${base}/ping`, { cache: "no-store" });
  const text = await res.text();
  return { ok: res.ok, status: res.status, text };
}

async function getPongs(base: string): Promise<Pong[]> {
  const res = await fetch(`${base}/pong`, { cache: "no-store" });
  if (!res.ok) return [];
  return res.json();
}

export default async function Home() {
  const base = await getBase();

  const [ping, pongs] = await Promise.all([getPing(base), getPongs(base)]);

  async function createPong(formData: FormData) {
    "use server";
    const base = process.env.BACKEND_URL ?? "http://api.localhost";

    const message = String(formData.get("message") ?? "").trim();
    if (!message) return;

    await fetch(`${base}/pong`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      cache: "no-store",
      body: JSON.stringify({ message }),
    });
  }

  return (
    <main style={{ padding: 24, fontFamily: "system-ui" }}>
      <h1 style={{ fontSize: 28, marginBottom: 16 }}>Backend Smoke Test</h1>

      <section style={{ marginBottom: 24 }}>
        <h2 style={{ fontSize: 20, marginBottom: 8 }}>Ping</h2>
        <div
          style={{
            padding: 12,
            border: "1px solid #e5e5e5",
            borderRadius: 12,
          }}
        >
          <div style={{ opacity: 0.7, fontSize: 12, marginBottom: 8 }}>
            BASE: {base}
          </div>
          <div style={{ fontWeight: 600 }}>
            {ping.ok ? ping.text : `Error ${ping.status}: ${ping.text}`}
          </div>
        </div>
      </section>

      <section style={{ marginBottom: 24 }}>
        <h2 style={{ fontSize: 20, marginBottom: 8 }}>Create Pong</h2>

        <form action={createPong} style={{ display: "flex", gap: 8 }}>
          <input
            name="message"
            placeholder="message..."
            style={{
              padding: "10px 12px",
              borderRadius: 12,
              border: "1px solid #e5e5e5",
              minWidth: 260,
            }}
          />
          <button
            type="submit"
            style={{
              padding: "10px 14px",
              borderRadius: 12,
              border: "1px solid #e5e5e5",
              cursor: "pointer",
              fontWeight: 600,
            }}
          >
            Save
          </button>
        </form>
        <div style={{ marginTop: 8, fontSize: 12, opacity: 0.7 }}>
          (Server Action → POST {base}/pong)
        </div>
      </section>

      <section>
        <h2 style={{ fontSize: 20, marginBottom: 8 }}>Pongs</h2>
        <div
          style={{
            padding: 12,
            border: "1px solid #e5e5e5",
            borderRadius: 12,
          }}
        >
          {pongs.length === 0 ? (
            <div style={{ opacity: 0.7 }}>No pongs yet.</div>
          ) : (
            <ul style={{ margin: 0, paddingLeft: 18 }}>
              {pongs.map((p) => (
                <li key={p.id}>
                  <span style={{ opacity: 0.6, marginRight: 8 }}>#{p.id}</span>
                  {p.message}
                </li>
              ))}
            </ul>
          )}
        </div>
        <div style={{ marginTop: 8, fontSize: 12, opacity: 0.7 }}>
          (Server render → GET {base}/pong)
        </div>
      </section>
    </main>
  );
}
