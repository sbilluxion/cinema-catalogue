interface Props {
  genres: string[];
  selected: string[];
  onChange: (selected: string[]) => void;
}

export function GenreOptions({ genres, selected, onChange }: Props) {
  return (
    <div className="genre-options">
      {genres.map(genre => (
        <label key={genre}>
          <input type="checkbox" checked={selected.includes(genre)}
            onChange={event => onChange(event.target.checked
              ? [...selected, genre]
              : selected.filter(value => value !== genre))} />
          <span>{genre}</span>
        </label>
      ))}
    </div>
  );
}
