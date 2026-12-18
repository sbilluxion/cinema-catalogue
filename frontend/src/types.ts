export type Status = 'watched' | 'planned';

export interface Movie {
  id: number;
  title: string;
  genre?: string;
  genres?: string[];
  poster_url?: string;
  poster?: string;
  is_validated?: boolean;
  validated?: boolean;
  genres: string[];
  year: number;
  rating: number | null;
  status: Status;
  comment: string;
  created_at: string;
}

export type MovieInput = {
  title: string;
  genres: string[];
  year: number | null;
  rating: number | null;
  status: Status;
  comment: string;
} & ({ genre: string } | { genres: string[] });

export interface MovieList {
  items: Movie[];
  count: number;
}

export type FieldErrors = Record<string, string>;
