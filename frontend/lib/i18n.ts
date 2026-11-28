import messages from "../messages/zh-TW.json" with { type: "json" };

// Every user-facing string lives in messages/ (decision 11); code refers to it by key.
export type MessageKey = keyof typeof messages;

/** t returns the message for key with each {name} replaced by vars[name]. */
export function t(key: MessageKey, vars: Record<string, string | number> = {}): string {
  return messages[key].replace(/\{(\w+)\}/g, (whole, name: string) => String(vars[name] ?? whole));
}

/** isMessageKey reports whether a string received from the server names a message. */
export function isMessageKey(key: string): key is MessageKey {
  return Object.hasOwn(messages, key);
}
