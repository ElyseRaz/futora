type DataNoticeProps = {
  error?: string;
  stale?: boolean;
};

function DataNotice({ error, stale = false }: DataNoticeProps) {
  if (error) {
    return (
      <div role="alert" className="mb-6 rounded-lg border border-amber-300 bg-amber-50 px-4 py-3 text-sm text-amber-950">
        Une source de données est indisponible ; un contenu de secours peut être affiché. <span className="font-medium">{error}</span>
      </div>
    );
  }

  if (stale) {
    return (
      <div role="status" className="mb-6 rounded-lg border border-sky-300 bg-sky-50 px-4 py-3 text-sm text-sky-950">
        Affichage d’un relevé en cache ; les données n’ont pas pu être actualisées.
      </div>
    );
  }

  return null;
}

export { DataNotice };
