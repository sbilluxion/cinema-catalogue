import { useRef, useState } from 'react';
import { ChevronDown, ChevronUp, SlidersHorizontal, X } from 'lucide-react';
import { useDismiss } from './useDismiss';
import { GenreOptions } from './GenreOptions';

interface FiltersProps {
  status: string;
  genres: string[];
  selected: string[];
  onStatus: (value: string) => void;
  onGenres: (values: string[]) => void;
  reset: () => void;
}

const statuses = [['all', 'Все фильмы'], ['planned', 'В планах'], ['watched', 'Посмотрел'], ['in progress', 'Смотрю']];
const initialLimit = 7;

export function Filters({ status, genres, selected, onStatus, onGenres, reset }: FiltersProps) {
  const [expanded, setExpanded] = useState(false);
  const [open, setOpen] = useState(false);
  const panel = useRef<HTMLElement>(null);
  useDismiss(panel, open, setOpen);
  const visible = expanded ? genres : genres.filter((genre, i) => i < initialLimit || selected.includes(genre));
  const active = selected.length + Number(status !== 'all');
  return <aside ref={panel} aria-label="Фильтры">
    <button className="mobile-filters" aria-expanded={open} aria-controls="filters" onClick={() => setOpen(!open)}>
      <SlidersHorizontal />Фильтры{active > 0 && <span>{active}</span>}{open ? <ChevronUp /> : <ChevronDown />}
    </button>
    <div id="filters" className={open ? 'open' : ''}>
      <div className="filter-title">
        <h2><SlidersHorizontal />Фильтры</h2>
        <button className="link" onClick={reset}>Сбросить</button>
      </div>
      <fieldset>
        <legend>Статус</legend>
        {statuses.map(([id, label]) => <label key={id}>
          <input type="radio" name="status" checked={status === id} onChange={() => onStatus(id)} />{label}
        </label>)}
      </fieldset>
      <div className="rule" />
      <fieldset>
        <legend>Жанры</legend>
        {selected.length > 0 && <button className="clear-genres link" onClick={() => onGenres([])}
          aria-label="Сбросить жанры">{selected.length} <X /></button>}
        <p>Любой из выбранных</p>
        <GenreOptions genres={visible} selected={selected} onChange={onGenres} />
        {genres.length > initialLimit && (expanded || visible.length < genres.length) &&
          <button className="link expand" aria-expanded={expanded} onClick={() => setExpanded(!expanded)}>
            {expanded ? <>Свернуть <ChevronUp /></> : <>Показать ещё {genres.length - visible.length} <ChevronDown /></>}
          </button>}
      </fieldset>
      <button className="primary show-results" onClick={() => setOpen(false)}>К фильмам</button>
    </div>
  </aside>;
}
