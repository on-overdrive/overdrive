import type { ImageVersions } from '@backend/features/diffs';
import type { FileChange } from '@backend/domain';

/** Reads a changed image as it was and as it is. */
export type ImageLoader = (change: FileChange) => Promise<ImageVersions>;

const IMAGE_EXTENSIONS = new Set([
  'png',
  'jpg',
  'jpeg',
  'gif',
  'webp',
  'avif',
  'bmp',
  'ico',
  'svg',
]);

/** Whether the file is an image the interface can show. */
export function isImage(path: string): boolean {
  const extension = path.split('.').pop()?.toLowerCase() ?? '';
  return path.includes('.') && IMAGE_EXTENSIONS.has(extension);
}
