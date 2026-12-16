package destinations

// scriptIntegrityPattern matches the dashboard's SRI format: zero to five
// space-separated SHA-384 hashes (or an empty value).
const scriptIntegrityPattern = `^$|^sha384-[A-Za-z0-9+/]{64}( sha384-[A-Za-z0-9+/]{64}){0,4}$`
