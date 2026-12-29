import { expect, test } from "bun:test";
import { answer } from "./service";
import type { Mail } from "./service";

const alert = {
  topic: "kit-1",
  title: "Kit is down",
  message: "It stopped.",
  email: "Me@example.org",
  click: "https://kit.example.org/dashboard",
};

const mail: Mail = {
  to: "me@example.org",
  subject: "Kit is down",
  text: "It stopped.\n\nhttps://kit.example.org/dashboard",
};

/** Asks the service, and says its status and what it did. */
async function ask(
  method: string,
  path: string,
  body?: unknown,
  token = "right",
  secret = "right",
) {
  const did: unknown[] = [];
  const request = new Request(`https://alerts.example.org${path}`, {
    method,
    headers: { Authorization: `Bearer ${token}` },
    body: body === undefined ? undefined : JSON.stringify(body),
  });

  const { status } = await answer(request, {
    token: secret,
    recipients: "other@example.org, me@example.org",
    send: async (sent) => void did.push(["send", sent]),
    hold: async (...held) => void did.push(["hold", ...held]),
    drop: async (name) => void did.push(["drop", name]),
  });

  return { status, did };
}

test("an alert is mailed at once, held for later, or dropped", async () => {
  expect(await ask("POST", "/", alert)).toEqual({
    status: 204,
    did: [["send", mail]],
  });

  const later = { ...alert, delay: "45m", sequence_id: "down" };
  expect(await ask("POST", "/", later)).toEqual({
    status: 204,
    did: [["hold", "kit-1/down", mail, 45]],
  });

  expect(await ask("DELETE", "/kit-1/down")).toEqual({
    status: 204,
    did: [["drop", "kit-1/down"]],
  });
});

test("nothing is done for a request that may not or cannot be served", async () => {
  const refusals: [string, number, Parameters<typeof ask>][] = [
    ["a wrong token", 401, ["POST", "/", alert, "wrong"]],
    ["a service without a token", 401, ["POST", "/", alert, "", ""]],
    [
      "a stranger's address",
      403,
      ["POST", "/", { ...alert, email: "you@example.org" }],
    ],
    ["no address", 400, ["POST", "/", { ...alert, email: "" }]],
    ["no JSON object", 400, ["POST", "/", "hello"]],
    [
      "a delay that is no time",
      400,
      ["POST", "/", { ...alert, delay: "soon", sequence_id: "down" }],
    ],
    ["a delay without a name", 400, ["POST", "/", { ...alert, delay: "45m" }]],
    ["another page", 404, ["GET", "/"]],
  ];

  for (const [name, status, request] of refusals)
    expect({ name, ...(await ask(...request)) }).toEqual({
      name,
      status,
      did: [],
    });
});
