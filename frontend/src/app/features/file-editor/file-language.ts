import type { Extension } from '@codemirror/state';

/** The syntax highlighting of a file, chosen from its name; none for an unknown kind. */
export async function languageFor(filePath: string): Promise<Extension> {
  const { LanguageDescription } = await import('@codemirror/language');
  const { languages } = await import('@codemirror/language-data');
  const description = LanguageDescription.matchFilename(languages, filePath);
  return description ? await description.load() : [];
}
