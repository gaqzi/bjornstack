# Remove an upload

As a customer, I need to remove a file I uploaded, so that nobody can see
it any more.

## Acceptance

Add `removeUpload(name, files)` in `src/remove-upload.ts`. It removes the
file and its preview, `<name>.preview`, from the store. The page's Remove
button, the next story, calls it.

Black-box: none.

## Where

- `src/file-store.ts`: the `FileStore` interface.
- `src/disk-store.ts` and `src/http-store.ts`: the two stores in use.
- TypeScript, run by Node 24 with no install. Node is not on this machine,
  so the test suite is not run; judge the diff by reading it.
