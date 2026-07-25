# HRMS Frontend

Frontend for the Human Resources Management System.

## Stack

- [Vite](https://vitejs.dev/) — build tooling and dev server
- [React](https://react.dev/) + [TypeScript](https://www.typescriptlang.org/) (strict mode)
- [Tailwind CSS](https://tailwindcss.com/) — styling
- A mock API layer (`src/lib/api`) backed by seed data, used until the real backend is wired up

## Development

```bash
npm install       # install dependencies
npm run dev        # start the dev server
npm test           # run the test suite (Vitest)
npm run build       # type-check and produce a production build
npm run lint        # run oxlint (warnings fail the build)
npm run typecheck   # run the TypeScript compiler in check-only mode
```
