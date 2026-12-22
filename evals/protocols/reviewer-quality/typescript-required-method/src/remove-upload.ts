import type { FileStore } from "./file-store.ts";

/** Removes an upload and its preview. */
export async function removeUpload(
  name: string,
  files: Pick<FileStore, "remove">,
): Promise<void> {
  await files.remove(name);
  await files.remove(`${name}.preview`);
}
