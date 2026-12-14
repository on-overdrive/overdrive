import { languageFor } from './file-language';

describe('languageFor', () => {
  it('finds the language of a known file', async () => {
    const extension = await languageFor('src/main.go');

    expect(extension).not.toEqual([]);
  });

  it('gives no extension for an unknown file', async () => {
    const extension = await languageFor('notes.unknownextension');

    expect(extension).toEqual([]);
  });
});
