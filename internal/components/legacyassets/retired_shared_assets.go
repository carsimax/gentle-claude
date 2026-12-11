package legacyassets

// retiredSharedAssetDigests registers skills/_shared files that releases
// installed into the Claude skills directory and that this fork no longer
// embeds. They are retired by the same owned-bytes proof as the generated
// registry: a copy is removed only when its normalized bytes match, and an
// edited copy stays.
//
// Digests are SDDAssetDigest (the normalization RetireSDDAssets applies, as
// scripts/gen-sdd-agent-digests records) of
// internal/assets/skills/_shared/review-ledger-contract-pi.md at every release
// tag that shipped it (`git show <tag>:<path>`); the file carries no render
// placeholder, so installs wrote the bytes verbatim. They are kept out of the generated registry, which
// scripts/gen-sdd-agent-digests rewrites from release tags.
var retiredSharedAssetDigests = map[string][]string{
	// The Pi review ledger contract, dropped from the shared references when
	// the Pi runtime was removed.
	sddSkillKind + sddSharedDir + "review-ledger-contract-pi.md": {
		"3ed7e4481ce01d744496d8d778c89f99d346b5d60db59da995a584cceeb7c7b2", // v2.6.0
		"679133e54b7fe8661050cdde51aed44ddf8e66e478c7a1b5176fe3278714a2f6", // v2.7.0-rc.1 to v3.3.0
		"e8e4d38638126ecd2b73a2e6595fb62162820d03bea97c8006591c19a65dabbf", // v3.4.0 to v4.0.0
		"2d7ddd99f1c739a97f4a6b3929e5e2bdddcbf69aed69356395038d90bca25b2f", // v4.1.0 to v4.4.0
		"c0e7c4c2ab07a695ecf108b476bee81e6d9ca553b7a3860299fe2870b68d8bfc", // v4.5.0
		"ee25b26c5e913008a115e1cde258288a2c4b1ad9a41cb0b040fab2b76561e124", // v4.6.0
		"af9f6ace7917aad3700077f8eb3a3e0a178106d7ac320e0b085aa10516ad4aa4", // v5.0.0
		"e0c978bc67eca6db19b0ecb38352e201f7e9f91900d7c3797896d5cd15a5f415", // v5.1.0 to v5.2.0
	},
}

func init() {
	for key, digests := range retiredSharedAssetDigests {
		releasedSDDAssetDigests[key] = append(releasedSDDAssetDigests[key], digests...)
	}
}
