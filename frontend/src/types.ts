export type Status = 'watched' | 'planned';

export interface Movie {
  id: number;
  title: string;
  genre: string;
  year: number;
  rating: number;
  status: Status;
  comment: string;
  created_at: string;
}

export interface MovieInput {
  title: string;
  genre: string;
  year: number | null;
  rating: number | null;
  status: Status;
  comment: string;
  confirmed_unvalidation?: boolean;
}

export interface MovieList {
  items: Movie[];
  count: number;
}

export type FieldErrors = Record<string, string>;
