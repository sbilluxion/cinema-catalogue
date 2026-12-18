export type Status = 'watched' | 'planned';

export interface Movie {
  id: number;
  title: string;
  genres: string[];
  year: number;
  rating: number | null;
  status: Status;
  comment: string;
  created_at: string;
}

export interface MovieInput {
  title: string;
  genres: string[];
  year: number | null;
  rating: number | null;
  status: Status;
  comment: string;
}

export interface MovieList {
  items: Movie[];
  count: number;
}

export type FieldErrors = Record<string, string>;
