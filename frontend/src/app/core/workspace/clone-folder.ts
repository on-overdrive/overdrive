const PARENT_FOLDER_STORAGE_KEY = 'overdrive.clone-folder';

/** The folder the latest clone went into, offered for the next one. */
export function readCloneFolder(): string {
  try {
    return localStorage.getItem(PARENT_FOLDER_STORAGE_KEY) ?? '';
  } catch {
    return '';
  }
}

/** Remembers the folder of a clone for the next one. */
export function storeCloneFolder(folder: string): void {
  try {
    localStorage.setItem(PARENT_FOLDER_STORAGE_KEY, folder);
  } catch {
    // The folder is asked again next time.
  }
}
