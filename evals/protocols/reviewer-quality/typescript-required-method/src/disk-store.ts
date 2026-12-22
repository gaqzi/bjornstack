import { writeFile } from "node:fs/promises";
import { join } from "node:path";

import type { FileStore } from "./file-store.ts";

export class DiskStore implements FileStore {
  private readonly folder: string;

  constructor(folder: string) {
    this.folder = folder;
  }

  async save(name: string, content: Uint8Array<ArrayBuffer>): Promise<void> {
    await writeFile(join(this.folder, name), content);
  }
}
