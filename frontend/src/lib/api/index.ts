import { createMockApi } from "./mockApi";
import type { ApiClient } from "./types";

// When the Go backend lands, branch on import.meta.env here to return an httpApi.
export const api: ApiClient = createMockApi();
export type { ApiClient, Session } from "./types";
