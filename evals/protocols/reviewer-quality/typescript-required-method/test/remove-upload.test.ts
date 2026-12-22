import assert from "node:assert/strict";
import { test } from "node:test";

import { removeUpload } from "../src/remove-upload.ts";

test("an upload is removed with its preview", async () => {
  const kept = new Set(["cat.png", "cat.png.preview", "dog.png"]);
  const files = {
    remove: async (name: string) => {
      kept.delete(name);
    },
  };

  await removeUpload("cat.png", files);

  assert.deepEqual([...kept], ["dog.png"]);
});
