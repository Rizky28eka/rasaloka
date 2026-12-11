# CI/CD

## CI
`.github/workflows/ci.yml` berjalan pada setiap push ke `main` dan pull request. Isinya lint/analisis, tes, dan build tiap bagian produk. Rilis tidak dibuat oleh CI.

## CD berbasis tag
`.github/workflows/release.yml` berjalan saat tag `v*` didorong, atau manual lewat `workflow_dispatch` (input `dry_run`, bawaan `true`).

- Job `detect` memeriksa berkas manifest yang ada; job build hanya jalan bila manifestnya ada. Tanpa manifest, workflow tetap hijau.
- Artefak: backend Go (arsip biner linux), web SvelteKit (arsip hasil build), dan APK debug Flutter.
- Job `release` hanya jalan bila pemicunya tag dan `dry_run` bukan `true`; ia membuat GitHub Release dengan `gh release create --generate-notes`.
- Tidak ada kunci penandatanganan atau rahasia. APK yang dihasilkan adalah APK debug, bukan untuk toko aplikasi.

## Membuat rilis
1. Pastikan CI di `main` hijau.
2. Uji tanpa rilis: Actions, Release, Run workflow, biarkan `dry_run` dicentang.
3. Buat tag dan dorong: `git tag v0.1.0 && git push origin v0.1.0`.
4. Periksa halaman Releases di GitHub.

Deploy ke server dilakukan manual oleh pemilik; workflow ini tidak mengakses server.
