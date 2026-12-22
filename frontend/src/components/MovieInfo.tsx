import { useRef, useState } from 'react';
import { BadgeCheck, Bookmark, Check, CircleDashed, Ellipsis, Film, Pencil, Plus, Star, Trash2, Loader } from 'lucide-react';
import type { Movie } from '../types';
import { useDismiss } from './useDismiss';
import './MovieInfo.css';

function Poster({ movie }: { movie: Movie }) {
  const src = (movie.poster ?? movie.poster_url)?.trim();
  const [failed, setFailed] = useState('');
  return <span className="poster" aria-hidden="true">
    {src && src !== 'N/A' && failed !== src
      ? <img src={src} alt="" loading="lazy" referrerPolicy="no-referrer" onError={() => setFailed(src)} />
      : <span className={'placeholder tone-' + movie.id % 3}>
        <Film /><strong>{movie.title}</strong><small>{movie.year}</small>
      </span>}
  </span>;
}

function Status({ movie }: { movie: Movie }) {
  switch (movie.status) {
    case 'watched':
      return <span className="status watched"><Check />Посмотрел</span>;
    case 'in progress':
      return <span className="status in-progress"><Loader />Смотрю</span>;
    case 'planned':
      return <span className="status planned"><Bookmark />В планах</span>;
  }
}

function Rating({ movie }: { movie: Movie }) {
  if (movie.status !== 'watched' || movie.rating == null) return null;
  return <span className="rating" aria-label={`Оценка ${movie.rating} из 10`}>
    <Star fill="currentColor" />{movie.rating}<span>/10</span>
  </span>;
}

interface MovieProps {
  movie: Movie;
  onEdit?: () => void;
}

interface CardProps extends MovieProps {
  onOpen: () => void;
  onDelete: () => void;
}

function Actions({ movie, onEdit, onDelete }: Omit<CardProps, 'onOpen'>) {
  const ref = useRef<HTMLDivElement>(null);
  const [open, setOpen] = useState(false);
  useDismiss(ref, open, setOpen);
  return <div className="card-tools" ref={ref}>
    <button className="icon" aria-label={`Действия с фильмом ${movie.title}`} aria-expanded={open}
      onClick={() => setOpen(!open)}><Ellipsis /></button>
    {open && <div className="actions" onClick={() => setOpen(false)}>
      <button disabled={!onEdit} onClick={onEdit}><Pencil />Изменить</button>
      <button className="remove" onClick={onDelete}><Trash2 />Удалить</button>
    </div>}
  </div>;
}

export function MovieCard({ movie, onEdit, onOpen, onDelete }: CardProps) {
  const genres = movie.genres?.join(', ') || movie.genre || '';
  return <li className="movie-card">
    <button className="movie-open" onClick={onOpen} aria-label={`${movie.title}, ${movie.year}`}>
      <Poster movie={movie} />
      <Rating movie={movie} />
      <span className="name" title={movie.title}>{movie.title}</span>
      <span className="meta" title={genres}>{movie.year} <span>·</span> {genres}</span>
      <Status movie={movie} />
    </button>
    <Actions movie={movie} onEdit={onEdit} onDelete={onDelete} />
  </li>;
}

export function MovieDetails({ movie, onEdit, onComment }: MovieProps & { onComment: () => void }) {
  const verified = movie.is_validated ?? movie.validated;
  const date = new Date(movie.created_at);
  return <>
    <div className="movie-details">
      <Poster movie={movie} />
      <div className="identity">
        <div className="year">{movie.year}</div>
        <h2>{movie.title}</h2>
        <div className="tags">{(movie.genres ?? (movie.genre ? [movie.genre] : [])).map(genre => <span key={genre}>{genre}</span>)}</div>
        <div className="personal"><Status movie={movie} /><Rating movie={movie} /></div>
      </div>
      <div className="notes">
        <h3>Мой комментарий</h3>
        {movie.comment?.trim() ? <p>{movie.comment}</p>
          : onEdit ? <button className="link" onClick={onComment}><Plus />Добавить комментарий</button>
          : <p>Без комментария</p>}
      </div>
      <div className={verified ? 'verification verified' : 'verification'}>
        {verified ? <BadgeCheck /> : <CircleDashed />}
        {verified ? 'Фильм найден во внешнем каталоге'
          : verified === false ? 'Фильм добавлен без проверки' : 'Нет данных о проверке'}
      </div>
    </div>
    <div className="movie-footer">
      <span>Добавлен <time dateTime={movie.created_at} title={date.toLocaleString('ru-RU')}>
        {date.toLocaleDateString('ru-RU', { dateStyle: 'long' })}
      </time></span>
      <button className="primary" disabled={!onEdit} onClick={onEdit}><Pencil />Редактировать</button>
    </div>
  </>;
}
