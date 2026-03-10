export interface User {
  id: string;
  email: string;
  name: string;
  is_admin: boolean;
  timezone: string;
  created_at: string;
  updated_at: string;
}

export interface Keyword {
  id: string;
  user_id: string;
  keyword: string;
  search_engines: string[];
  target_position: number;
  is_active: boolean;
  search_volume?: number;
  last_volume_check?: string;
  created_at: string;
  updated_at: string;
}

export interface Ranking {
  id: string;
  keyword_id: string;
  search_engine: string;
  position: number;
  page_title?: string;
  page_url?: string;
  checked_at: string;
}

export interface AuthResponse {
  token: string;
  user: User;
}