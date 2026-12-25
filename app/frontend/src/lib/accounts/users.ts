import type { Perm, Role } from '#lib/core/session.svelte.ts';

// A person as the People page gets them.
export interface User {
	id: number;
	name: string;
	role: Role;
	state: 'active' | 'disabled' | 'locked';
	perms: Perm[];
	two_factor: boolean;
	password: boolean;
	links: { provider: string; name: string }[];
	sso_links?: { kind: 'oidc' | 'forward_auth'; issuer: string; name: string }[];
	created_at: string;
	avatar?: string | null;
	last_seen_at?: string;
	max_rating?: string;
	email?: string;
	rating_country?: string;
	off_reason?: string;
	hidden_parts?: string[];
	personal_view?: boolean;
}
