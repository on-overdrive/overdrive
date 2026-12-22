import { friendlyModelName } from '../model-names';
import type { ComboboxOption } from './combobox';

/** The models of an agent as suggestions, found by identifier or by name, such as "opus 5.6". */
export function modelOptions(models: readonly string[] | null | undefined): ComboboxOption[] {
  return (models ?? []).map((value) => {
    const name = friendlyModelName(value);
    return { value, detail: name, keywords: name };
  });
}
