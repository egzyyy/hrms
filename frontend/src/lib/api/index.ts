import { createMockApi } from "./mockApi";
import { createHttpApi } from "./httpApi";
import type { ApiClient } from "./types";

// Switch to the real Go backend by running in "real" mode (npm run dev:real),
// which loads .env.real (VITE_USE_REAL_API=true). Default is the in-memory mock.
const useReal = import.meta.env.VITE_USE_REAL_API === "true";

export const api: ApiClient = useReal ? createHttpApi() : createMockApi();
export { clearToken } from "./token";
export type { ApiClient, Session } from "./types";
