// Only the key is stored, never message text or credentials. Keeping it across
// reloads prevents an unresolved explicitly created copy from becoming another.
type KeyStorage = Pick<Storage, "getItem" | "setItem">

function slot(base: string): string {
  return `telesync.manual-copy.v1.${base}`
}

export function currentCopyKey(storage: KeyStorage, base: string): string {
  return storage.getItem(slot(base)) ?? base
}

export function confirmSeparateCopy(
  storage: KeyStorage,
  base: string,
  expected: string,
  uuid: () => string = () => crypto.randomUUID()
): string {
  const current = currentCopyKey(storage, base)
  // A repeated confirmation for the same old operation must not rotate again.
  if (current !== expected) return current
  const key = `pub-new-v1-${uuid()}`
  storage.setItem(slot(base), key)
  if (currentCopyKey(storage, base) !== key)
    throw new Error("storage unavailable")
  return key
}
