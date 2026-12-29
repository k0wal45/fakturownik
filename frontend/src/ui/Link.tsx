import type { ComponentProps } from "react";
import { cx } from "./cx";
import styles from "./Link.module.css";

type Props = ComponentProps<"a"> & {
  /** Osobny odnośnik, a nie słowo w zdaniu: na telefonie ma wysokość wygodną dla palca. */
  standalone?: boolean;
  /** Bez rozmiaru dziedziczy pismo z otoczenia. */
  size?: "medium";
  weight?: "bold";
  /** Otwiera się w nowej karcie. */
  external?: boolean;
};

export function Link({ standalone, size, weight, external, className, ...props }: Props) {
  return (
    <a
      {...(external && { target: "_blank", rel: "noreferrer" })}
      {...props}
      className={cx(styles.link, standalone && styles.standalone, className)}
      data-size={size}
      data-weight={weight}
    />
  );
}
