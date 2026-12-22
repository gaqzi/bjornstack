import type { FileStore } from "./file-store.ts";

export class HttpStore implements FileStore {
  private readonly baseUrl: string;

  constructor(baseUrl: string) {
    this.baseUrl = baseUrl;
  }

  async save(name: string, content: Uint8Array<ArrayBuffer>): Promise<void> {
    const url = `${this.baseUrl}/${encodeURIComponent(name)}`;
    const response = await fetch(url, { method: "PUT", body: content });
    if (!response.ok) {
      throw new Error(`save ${name}: got status ${response.status}, want 2xx`);
    }
  }
}
