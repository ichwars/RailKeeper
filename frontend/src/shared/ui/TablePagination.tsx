import { ChevronFirst, ChevronLast, ChevronLeft, ChevronRight } from "lucide-react";
import { useEffect, useState } from "react";
import { useI18n } from "../i18n";
import { useProfileTableLayout } from "../useProfileTableLayout";
import { AppChoiceInput } from "./AppChoiceInput";
import { AppSelect } from "./AppSelect";

const pageSizes = [15, 30, 50, 100];

export function useTablePagination<T>(table: string, rows: readonly T[], scope: string) {
  const { t } = useI18n();
  const [message, setMessage] = useState("");
  const { layout: size, commit } = useProfileTableLayout({
    settingKey: `railkeeper.${table}.pageSize`,
    defaultLayout: pageSizes[0],
    parse: (raw) => pageSizes.find(size => String(size) === raw) ?? pageSizes[0],
    serialize: String,
    onLoadError: () => setMessage(t("table.pagination.loadError")),
    onSaveError: () => setMessage(t("table.pagination.saveError")),
  });
  const [position, setPosition] = useState({ scope, index: 0 });
  useEffect(() => { setPosition({ scope, index: 0 }); }, [scope]);
  const pageCount = Math.max(1, Math.ceil(rows.length / size));
  const index = position.scope === scope ? Math.min(position.index, pageCount - 1) : 0;
  const start = index * size;
  const page = rows.slice(start, start + size);
  const controls = {
    total: rows.length, size, index, pageCount, start, end: start + page.length, message,
    onPage: (index: number) => setPosition({ scope, index }),
    onSize: (size: number) => {
      setMessage("");
      setPosition({ scope, index: 0 });
      commit(() => size);
    }
  };
  return { page, controls, scrollKey: JSON.stringify([scope, index, size]) };
}

export function TablePagination({ controls, pageSelected, onTogglePage }: {
  controls: ReturnType<typeof useTablePagination>["controls"];
  pageSelected?: boolean;
  onTogglePage?: () => void;
}) {
  const { t } = useI18n();
  const { total, size, index, pageCount, start, end, message, onPage, onSize } = controls;
  return (
    <div className="table-pagination">
      <div className="table-pagination-range">
        <span aria-live="polite">{t("table.pagination.range", { start: total ? start + 1 : 0, end, total })}</span>
        {onTogglePage && total > 0 && (
          <label className="table-page-selection">
            <AppChoiceInput type="checkbox" checked={pageSelected} onChange={onTogglePage} />
            {t("table.pagination.selectPage")}
          </label>
        )}
      </div>
      <nav className="table-pagination-nav" aria-label={t("table.pagination.navigation")}>
        <label className="table-page-size">
          {t("table.pagination.size")}
          <AppSelect value={String(size)} popupMinWidth={88} aria-label={t("table.pagination.size")}
            onChange={event => onSize(Number(event.target.value))}>
            {pageSizes.map(size => <option key={size} value={size}>{size}</option>)}
          </AppSelect>
        </label>
        <button type="button" className="icon-button" disabled={index === 0} onClick={() => onPage(0)}
          aria-label={t("table.pagination.first")}><ChevronFirst size={17} aria-hidden="true" /></button>
        <button type="button" className="icon-button" disabled={index === 0} onClick={() => onPage(index - 1)}
          aria-label={t("table.pagination.previous")}><ChevronLeft size={17} aria-hidden="true" /></button>
        <span aria-live="polite">{t("table.pagination.page", { page: index + 1, total: pageCount })}</span>
        <button type="button" className="icon-button" disabled={index === pageCount - 1} onClick={() => onPage(index + 1)}
          aria-label={t("table.pagination.next")}><ChevronRight size={17} aria-hidden="true" /></button>
        <button type="button" className="icon-button" disabled={index === pageCount - 1} onClick={() => onPage(pageCount - 1)}
          aria-label={t("table.pagination.last")}><ChevronLast size={17} aria-hidden="true" /></button>
      </nav>
      {message && <p className="form-message" role="status">{message}</p>}
    </div>
  );
}
