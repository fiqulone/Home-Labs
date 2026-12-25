import { shallowRef } from "vue";

type Decision = {
  text: string;
  expected?: string;
  finish: (value: string | null) => void;
};

export const decision = shallowRef<Decision>();

export function askText(text: string, expected = "") {
  return ask(text, expected);
}

export async function approve(text: string) {
  return (await ask(text)) !== null;
}

function ask(text: string, expected?: string) {
  return new Promise<string | null>((resolve) => {
    if (decision.value) return resolve(null);
    decision.value = {
      text,
      expected,
      finish(value) {
        decision.value = undefined;
        resolve(value);
      },
    };
  });
}
