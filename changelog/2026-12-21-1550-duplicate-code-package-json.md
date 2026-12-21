### 2026.12.21.1550

> A monorepo of npm packages passes duplicate-code without cutting fields its packages need

- Feat: `duplicate-code` leaves out npm `package.json` files, in any folder
- Docs: requirement 0001.2.5 says so, and that every other JSON file still counts
- Test: copies in `package.json` files pass, and the same copies in another JSON file fail
