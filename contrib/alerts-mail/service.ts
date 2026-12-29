/** An alert as a bot sends it. The fields have the names that ntfy gives them. */
interface Alert {
  topic: string;
  title: string;
  message: string;
  email: string;
  click?: string;
  delay?: string;
  sequence_id?: string;
}

export interface Mail {
  to: string;
  subject: string;
  text: string;
}

/** What the service needs from where it runs. */
export interface Ports {
  /** The secret that each request carries. */
  token: string;
  /** The addresses that may get mail, separated by commas. */
  recipients: string;
  send: (mail: Mail) => Promise<void>;
  /** Keeps a mail under a name until its time, in place of the one it had. */
  hold: (name: string, mail: Mail, minutes: number) => Promise<void>;
  drop: (name: string) => Promise<void>;
}

const maxMinutes = 24 * 60;

/** Answers a bot: POST / sends an alert or holds it, DELETE /TOPIC/NAME drops one. */
export async function answer(
  request: Request,
  ports: Ports,
): Promise<Response> {
  if (!(await isAllowed(request, ports.token)))
    return refuse(401, "The token is wrong.");

  const path = new URL(request.url).pathname.slice(1);

  if (request.method === "DELETE" && /^[^/]+\/[^/]+$/.test(path)) {
    await ports.drop(path);
    return new Response(null, { status: 204 });
  }

  if (request.method !== "POST" || path !== "")
    return refuse(404, "There is nothing here.");

  return take(await request.json().catch(() => null), ports);
}

async function take(body: unknown, ports: Ports): Promise<Response> {
  if (!isAlert(body)) return refuse(400, "This is no alert.");

  const to = body.email.trim().toLowerCase();
  if (!listed(ports.recipients).includes(to))
    return refuse(403, "This service does not write to that address.");

  const mail = {
    to,
    subject: body.title,
    text: [body.message, body.click].filter(Boolean).join("\n\n"),
  };

  if (body.delay === undefined) {
    await ports.send(mail);
    return new Response(null, { status: 204 });
  }

  const minutes = Number(/^(\d+)m$/.exec(body.delay)?.[1]);
  if (!(minutes >= 1 && minutes <= maxMinutes) || !body.sequence_id)
    return refuse(400, "An alert for later needs minutes and a name.");

  await ports.hold(`${body.topic}/${body.sequence_id}`, mail, minutes);
  return new Response(null, { status: 204 });
}

function isAlert(body: unknown): body is Alert {
  if (typeof body !== "object" || body === null) return false;

  const fields = body as Record<string, unknown>;
  const isText = (name: string) =>
    typeof fields[name] === "string" && fields[name] !== "";
  const isTextOrMissing = (name: string) =>
    fields[name] === undefined || typeof fields[name] === "string";

  return (
    ["topic", "title", "message", "email"].every(isText) &&
    ["click", "delay", "sequence_id"].every(isTextOrMissing)
  );
}

function listed(recipients: string): string[] {
  return recipients
    .split(",")
    .map((address) => address.trim().toLowerCase())
    .filter(Boolean);
}

/** Compares digests, so the time it takes says nothing about the token. */
async function isAllowed(request: Request, token: string): Promise<boolean> {
  if (!token) return false;

  const given = request.headers.get("Authorization") ?? "";
  return (await digest(given)) === (await digest(`Bearer ${token}`));
}

async function digest(text: string): Promise<string> {
  const bytes = await crypto.subtle.digest(
    "SHA-256",
    new TextEncoder().encode(text),
  );
  return new Uint8Array(bytes).join();
}

function refuse(status: number, reason: string): Response {
  return new Response(reason, { status });
}
