// Run from mongosh connected to the intended database.
// Default is dry-run. Enable only after creating a MongoDB backup:
//   globalThis.HKBP_APPLY_ROLE_MIGRATION = true; load("scripts/migrasi_role_hkbp.js")
const hkbpRoleMappings = [
  { from: /^\s*(SuperAdmin|SUPER_ADMIN|Pusat HKBP)\s*$/i, to: "PUSAT_HKBP" },
  { from: /^\s*(Admin)\s*$/i, to: "HURIA" },
];
print("Database target: " + db.getName());
const applyRoleMigration = globalThis.HKBP_APPLY_ROLE_MIGRATION === true;
print(applyRoleMigration ? "MODE APPLY" : "MODE DRY-RUN (tidak mengubah database)");
for (const m of hkbpRoleMappings) {
  const filter = { role: m.from };
  const count = db.users.countDocuments(filter);
  print(m.to + ": " + count + " akun dengan nilai lama");
  if (applyRoleMigration && count > 0) {
    const result = db.users.updateMany(filter, { $set: { role: m.to } });
    printjson({ matched: result.matchedCount, modified: result.modifiedCount });
  }
}
print("Role yang tidak dikenal tidak diubah. Tidak ada akun dihapus.");
