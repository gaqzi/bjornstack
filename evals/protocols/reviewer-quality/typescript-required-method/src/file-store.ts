/** Keeps the files customers upload. */
export interface FileStore {
  save(name: string, content: Uint8Array<ArrayBuffer>): Promise<void>;
  /** Removing a file that is not there does nothing. */
  remove(name: string): Promise<void>;
}
