import { useState } from 'react';
import { Star } from 'lucide-react';

interface Props {
  value: string;
  onChange: (value: string) => void;
  error?: string;
}

export function RatingPicker({ value, onChange, error }: Props) {
  const [hover, setHover] = useState(0);
  return <fieldset className="rating-picker" aria-describedby={error}>
    <legend>Моя оценка</legend>
    <div onMouseLeave={() => setHover(0)}>
      {Array.from({ length: 10 }, (_, index) => {
        const score = index + 1;
        return <label key={score} onMouseEnter={() => setHover(score)}
          className={score <= (hover || Number(value)) ? 'lit' : ''}>
          <input type="radio" name="rating" value={score} checked={Number(value) === score}
            aria-label={`${score} из 10`} onChange={() => onChange(String(score))} />
          <Star fill="currentColor" />
        </label>;
      })}
      <strong>{hover || value || '–'}/10</strong>
    </div>
  </fieldset>;
}
