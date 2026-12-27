import { useEffect, useState } from "react";

import { api, type AccessoryArticleListItem, type MasterDataEntry } from "../../shared/api";
import { useI18n } from "../../shared/i18n";
import { useCompactInventory } from "../../shared/useCompactInventory";
import { TablePagination, useTablePagination } from "../../shared/ui/TablePagination";
import { ArticleCardGrid } from "./ArticleCardGrid";
import { ArticleCompactList } from "./ArticleCompactList";
import { ArticleEditorDialog } from "./ArticleEditorDialog";
import { ArticleMetrics } from "./ArticleMetrics";
import { ArticleOverviewHeader } from "./ArticleOverviewHeader";
import { ArticleTable } from "./ArticleTable";
import { ArticleToolbar } from "./ArticleToolbar";
import { AccessoryConfirmDialog } from "./AccessoryConfirmDialog";
import { persistArticleViewMode, storedArticleViewMode, type ArticleViewMode } from "./articleViewMode";
import { useArticleOverview } from "./useArticleOverview";
import { useArticleEditorController } from "./useArticleEditorController";
import { useArticleCoreMasterData } from "./useArticleCoreMasterData";
import { useAccessoryArticleSearchController } from "./useAccessoryArticleSearchController";
import { useArticleColumnPreferences } from "./useArticleColumnPreferences";

export type ArticleOpenMode = "view" | "edit";

type AccessoriesViewProps = {
  roles: string[];
  onCreateArticle?: () => void;
  onOpenArticle?: (id: string, mode: ArticleOpenMode) => void;
};

export function AccessoriesView({
  roles,
  onCreateArticle,
  onOpenArticle
}: AccessoriesViewProps) {
  const canRead = roles.some((role) => ["Admin", "Editor", "Viewer"].includes(role));
  const canEdit = roles.includes("Admin") || roles.includes("Editor");
  const canDelete = roles.includes("Admin");
  const overview = useArticleOverview({ enabled: canRead });
  const editor = useArticleEditorController({ roles, onSaved: overview.reload });
  const coreMasterData = useArticleCoreMasterData(editor.isOpen);
  const articleSearch = useAccessoryArticleSearchController({
    targetKey: editor.isOpen ? `${editor.mode}:${editor.article?.id || "new"}` : "closed",
    form: editor.form,
    readOnly: editor.isFormReadOnly,
    pendingImageCount: editor.pendingArticleImages.length,
    manufacturers: coreMasterData.manufacturers,
    gauges: coreMasterData.gauges,
    updateForm: editor.changeForm,
    addImages: editor.addPendingArticleImages
  });
  const [subtypeEntries, setSubtypeEntries] = useState<MasterDataEntry[]>([]);
  const [articleTypeEntries, setArticleTypeEntries] = useState<MasterDataEntry[]>([]);
  const [selectedArticleIDs, setSelectedArticleIDs] = useState<Set<string>>(new Set());
  const [pendingDeleteArticle, setPendingDeleteArticle] =
    useState<AccessoryArticleListItem | null>(null);
  const [viewMode, setViewMode] = useState<ArticleViewMode>(storedArticleViewMode);
  const [columnMessage, setColumnMessage] = useState("");
  const columnPreferences = useArticleColumnPreferences(setColumnMessage);
  const compactOverview = useCompactInventory();
  const { t } = useI18n();
  const { page, controls, scrollKey } = useTablePagination("accessories", overview.data.items,
    JSON.stringify([overview.filters, overview.sort, overview.direction]));
  const pageSelected = page.length > 0 && page.every(item => selectedArticleIDs.has(item.id));


  useEffect(() => {
    const params = new URLSearchParams(window.location.search);
    if (params.get("create") !== "1" || !canEdit) return;
    params.delete("create");
    window.history.replaceState(null, "", `${window.location.pathname}${params.size ? `?${params}` : ""}`);
    editor.openCreate();
  }, [canEdit, editor]);

  useEffect(() => {
    if (!canRead) return;
    let active = true;
    void api.masterData("accessory_subtype").then((entries) => {
      if (active) setSubtypeEntries(entries);
    }).catch(() => undefined);
    void api.masterData("article_type").then((entries) => {
      if (active) setArticleTypeEntries(entries);
    }).catch(() => undefined);
    return () => { active = false; };
  }, [canRead]);

  useEffect(() => {
    const visibleIDs = new Set(overview.data.items.map((item) => item.id));
    setSelectedArticleIDs((current) => {
      const next = new Set([...current].filter((id) => visibleIDs.has(id)));
      return next.size === current.size ? current : next;
    });
  }, [overview.data.items]);

  if (!canRead) {
    return <section className="panel"><p>{t("accessories.overview.noAccess")}</p></section>;
  }

  const openArticle = (article: AccessoryArticleListItem, mode: ArticleOpenMode) => {
    if (onOpenArticle) onOpenArticle(article.id, mode);
    else editor.openArticle(article.id, mode, article.hasUsageHistory);
  };
  const createArticle = onCreateArticle || editor.openCreate;
  const changeViewMode = (mode: ArticleViewMode) => {
    setViewMode(mode);
    persistArticleViewMode(mode);
  };
  const toggleSelection = (id: string) => setSelectedArticleIDs((current) => {
    const next = new Set(current);
    if (next.has(id)) next.delete(id);
    else next.add(id);
    return next;
  });
  const toggleAll = () => setSelectedArticleIDs((current) => {
    const visibleIDs = overview.data.items.map((item) => item.id);
    const allSelected = visibleIDs.length > 0 && visibleIDs.every((id) => current.has(id));
    return allSelected ? new Set() : new Set(visibleIDs);
  });

  const isFirstLoad = overview.loading && overview.data.items.length === 0;
  const hasNoArticles = overview.data.items.length === 0 &&
    overview.data.metrics.articleCount === 0 && !overview.hasActiveFilters;
  const hasNoResults = overview.data.items.length === 0 && !hasNoArticles;
  const showErrorOnly = Boolean(overview.error) && overview.data.items.length === 0;

  return (
    <>
      <ArticleOverviewHeader canEdit={canEdit} onCreate={createArticle} />
      {!canEdit ? <p className="article-read-only-note">{t("accessories.overview.readOnly")}</p> : null}
      <ArticleMetrics
        metrics={overview.data.metrics}
        activeStatus={overview.filters.status}
        onReset={overview.resetFilters}
        onStatusChange={(status) => overview.setFilter("status", status)}
      />
      <section className="panel inventory-panel article-overview-panel"
        aria-label={t("accessories.overview.listTitle")} aria-busy={overview.loading}>
        <div className="panel-head inventory-list-head article-list-head">
          <div className="inventory-title-line">
            <div>
            <h2>{t("accessories.overview.listTitle")}</h2>
            <p aria-live="polite">{t(overview.data.items.length === 1
              ? "accessories.toolbar.resultOne" : "accessories.toolbar.resultMany", {
              count: overview.data.items.length
            })}</p>
            </div>
          </div>
          <ArticleToolbar
            filters={overview.filters}
            options={overview.data.filters}
            articleTypeEntries={articleTypeEntries}
            viewMode={viewMode}
            hasActiveFilters={overview.hasActiveFilters}
            onViewModeChange={changeViewMode}
            columns={columnPreferences.columns}
            columnsLoading={columnPreferences.loading}
            onToggleColumn={columnPreferences.toggleColumn}
            onMoveColumn={columnPreferences.moveColumn}
            onResetColumns={columnPreferences.resetColumns}
            onFilterChange={overview.setFilter}
            onReset={overview.resetFilters}
          />
        </div>
        {columnMessage ? <p className="form-message" role="alert">{columnMessage}</p> : null}
        {overview.error ? <p className="form-message" role="alert">{overview.error}</p> : null}
        {showErrorOnly ? null : isFirstLoad ? (
          <p className="empty-state">{t("accessories.overview.loading")}</p>
        ) : hasNoArticles ? (
          <div className="empty-state article-empty-state">
            <p>{t("accessories.overview.empty")}</p>
            {canEdit ? (
              <button type="button" className="primary-button" onClick={createArticle}>
                {t("accessories.overview.createFirst")}
              </button>
            ) : null}
          </div>
        ) : hasNoResults ? (
          <div className="empty-state article-empty-state">
            <p>{t("accessories.overview.noResults")}</p>
            {overview.hasActiveFilters ? (
              <button type="button" className="secondary-button" onClick={overview.resetFilters}>
                {t("accessories.toolbar.reset")}
              </button>
            ) : null}
          </div>
        ) : (
          <>
            {compactOverview ? (
              <ArticleCompactList
                items={page}
                articleTypeEntries={articleTypeEntries}
                subtypeEntries={subtypeEntries}
                canEdit={canEdit}
                canDelete={canDelete}
                onView={(article) => openArticle(article, "view")}
                onEdit={(article) => openArticle(article, "edit")}
                onArchive={(article) => overview.archiveArticle(article.id)}
                onRestore={(article) => overview.restoreArticle(article.id)}
                onDelete={setPendingDeleteArticle}
              />
            ) : (
              <div className="article-desktop-content">
                {viewMode === "cards" ? (
                  <ArticleCardGrid
                    items={page}
                    articleTypeEntries={articleTypeEntries}
                    subtypeEntries={subtypeEntries}
                    canEdit={canEdit}
                    canDelete={canDelete}
                    onView={(article) => openArticle(article, "view")}
                    onEdit={(article) => openArticle(article, "edit")}
                    onArchive={(article) => overview.archiveArticle(article.id)}
                    onRestore={(article) => overview.restoreArticle(article.id)}
                    onDelete={setPendingDeleteArticle}
                  />
                ) : (
                  <ArticleTable
                    items={page}
                    allItems={overview.data.items}
                    compactActions
                scrollKey={scrollKey}
                    articleTypeEntries={articleTypeEntries}
                    subtypeEntries={subtypeEntries}
                    sort={overview.sort}
                    direction={overview.direction}
                    canEdit={canEdit}
                    canDelete={canDelete}
                    columns={columnPreferences.columns}
                    columnWidths={columnPreferences.widths}
                    columnWidthsLoading={columnPreferences.loading}
                    onPreviewColumnWidth={columnPreferences.previewColumnWidth}
                    onCommitColumnWidth={columnPreferences.commitColumnWidth}
                    selectedIDs={selectedArticleIDs}
                    onToggleSelection={toggleSelection}
                    onToggleAll={toggleAll}
                    onSort={overview.setSort}
                    onView={(article) => openArticle(article, "view")}
                    onEdit={(article) => openArticle(article, "edit")}
                    onArchive={(article) => overview.archiveArticle(article.id)}
                    onRestore={(article) => overview.restoreArticle(article.id)}
                    onDelete={setPendingDeleteArticle}
                  />
                )}
              </div>
            )}
            <TablePagination controls={controls} pageSelected={pageSelected}
              onTogglePage={compactOverview || viewMode !== "table" ? undefined : () => setSelectedArticleIDs(current => {
                const next = new Set(current);
                for (const item of page) {
                  if (pageSelected) next.delete(item.id);
                  else next.add(item.id);
                }
                return next;
              })} />
          </>
        )}
      </section>
      {editor.isOpen ? <ArticleEditorDialog
        key={editor.sessionKey}
        mode={editor.mode}
        form={editor.form}
        article={editor.article}
        activeTab={editor.activeTab}
        hasUsageHistory={editor.hasUsageHistory}
        saving={editor.saving}
        loading={editor.loading}
        error={editor.error}
        resourceError={editor.resourceError}
        fieldErrors={editor.fieldErrors}
        tabErrors={editor.tabErrors}
        subjectFieldErrors={editor.subjectFieldErrors}
        customFields={editor.customFields}
        customFieldsLoading={editor.customFieldsLoading}
        customFieldsError={editor.customFieldsError}
        articleTypeEntries={editor.articleTypeEntries}
        articleTypeEntriesLoading={editor.articleTypeEntriesLoading}
        articleTypeEntriesError={editor.articleTypeEntriesError}
        subtypeEntries={editor.subtypeEntries}
        subtypeEntriesLoading={editor.subtypeEntriesLoading}
        subtypeEntriesError={editor.subtypeEntriesError}
        manufacturerEntries={coreMasterData.manufacturers}
        gaugeEntries={coreMasterData.gauges}
        stockUnitEntries={coreMasterData.stockUnits}
        coreMasterDataLoading={coreMasterData.loading}
        coreMasterDataError={coreMasterData.error}
        duplicateCandidates={editor.duplicateCandidates}
        closeConfirmationOpen={editor.closeConfirmationOpen}
        hasUnsavedDraft={editor.hasUnsavedDraft}
        permissions={editor.permissions}
        resources={editor.resources}
        resourcesStale={editor.resourcesStale}
        returnFocusTo={editor.returnFocusTo}
        articleSearch={articleSearch}
        onChange={editor.changeForm}
        onTabChange={editor.setActiveTab}
        onSubmit={editor.submit}
        onRequestClose={editor.requestClose}
        onConfirmClose={editor.confirmClose}
        onCancelClose={editor.cancelClose}
        onConfirmDuplicate={editor.confirmDuplicateSave}
        onCancelDuplicate={editor.cancelDuplicateSave}
        onResourcesChanged={editor.refreshResources}
        onRetryResources={editor.retryResources}
        onRetryCustomFields={editor.retryCustomFields}
        onRetryArticleTypeEntries={editor.retryArticleTypeEntries}
        onRetrySubtypeEntries={editor.retrySubtypeEntries}
        onRetryCoreMasterData={coreMasterData.retry}
        onSubdraftDirty={editor.setSubdraftDirty}
      /> : null}
      <AccessoryConfirmDialog
        action={pendingDeleteArticle ? {
          title: t("accessories.delete.title"),
          body: t("accessories.delete.body", {
            inventoryNumber: pendingDeleteArticle.inventoryNumber,
            name: pendingDeleteArticle.name
          }),
          confirmLabel: t("accessories.delete.confirm"),
          dangerous: true,
          run: () => overview.deleteArticle(pendingDeleteArticle.id)
        } : null}
        onClose={() => setPendingDeleteArticle(null)}
      />
    </>
  );
}
