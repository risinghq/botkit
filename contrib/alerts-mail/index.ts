import { DurableObject } from "cloudflare:workers";
import { answer } from "./service";
import type { Mail } from "./service";

interface Env {
  HELD: DurableObjectNamespace<Held>;
  MAIL: SendEmail;
  ALERTS_FROM: string;
  ALERTS_TO: string;
  ALERTS_TOKEN: string;
}

/** Held keeps one mail until its time. */
export class Held extends DurableObject<Env> {
  async hold(mail: Mail, minutes: number): Promise<void> {
    this.ctx.storage.kv.put("mail", mail);
    await this.ctx.storage.setAlarm(Date.now() + minutes * 60_000);
  }

  async drop(): Promise<void> {
    await this.ctx.storage.deleteAlarm();
    await this.ctx.storage.deleteAll();
  }

  /** Cloudflare runs it again when the mail fails. */
  override async alarm(): Promise<void> {
    const mail = this.ctx.storage.kv.get<Mail>("mail");
    if (mail === undefined) return;

    await send(this.env, mail);
    this.ctx.storage.kv.delete("mail");
  }
}

async function send(env: Env, mail: Mail): Promise<void> {
  await env.MAIL.send({
    ...mail,
    from: { name: "Bot alerts", email: env.ALERTS_FROM },
  });
}

export default {
  fetch: (request, env) =>
    answer(request, {
      token: env.ALERTS_TOKEN,
      recipients: env.ALERTS_TO,
      send: (mail) => send(env, mail),
      hold: (name, mail, minutes) =>
        env.HELD.getByName(name).hold(mail, minutes),
      drop: (name) => env.HELD.getByName(name).drop(),
    }),
} satisfies ExportedHandler<Env>;
