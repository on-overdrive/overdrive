/** A text of the interface and what fills its placeholders. */
export interface Phrase {
  text: string;
  values: Record<string, string | number>;
}
