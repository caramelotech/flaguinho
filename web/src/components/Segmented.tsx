import { useId } from "react";

type Option<T extends string> = {
  value: T;
  label: string;
  count?: number;
};

type SegmentedProps<T extends string> = {
  legend: string;
  options: Option<T>[];
  value: T;
  onChange(value: T): void;
};

/** Escolha única entre poucas opções, todas à vista. */
export function Segmented<T extends string>({ legend, options, value, onChange }: SegmentedProps<T>) {
  const name = useId();
  return (
    <fieldset className="segmented">
      <legend className="visually-hidden">{legend}</legend>
      {options.map((option) => (
        <label key={option.value}>
          <input
            className="visually-hidden"
            type="radio"
            name={name}
            checked={option.value === value}
            onChange={() => onChange(option.value)}
          />
          {option.label}
          {option.count !== undefined && <span className="segmented__count">{option.count}</span>}
        </label>
      ))}
    </fieldset>
  );
}
