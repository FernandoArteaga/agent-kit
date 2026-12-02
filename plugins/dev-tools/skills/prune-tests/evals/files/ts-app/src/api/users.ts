export const USERS_URL = "/api/users";

export interface User { id: string; name: string }

export async function listUsers(fetchFn: typeof fetch = fetch): Promise<User[]> {
  const res = await fetchFn(USERS_URL, { method: "GET" });
  if (res.status === 401) throw new Error("unauthorized");
  if (!res.ok) throw new Error(`users request failed: ${res.status}`);
  return (await res.json()) as User[];
}
