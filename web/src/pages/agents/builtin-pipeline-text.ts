// Resolves the best localized text from a built-in pipeline's multilingual map,
// falling back to the primary English text when the requested language is absent.
export function resolveBuiltinPipelineText(
  localizedMap?: Record<string, string>,
  fallbackText?: string,
  lang?: string,
): string {
  const normalizedLang = (lang || 'en').toLowerCase();
  const langKey = normalizedLang.startsWith('vi')
    ? 'vi'
    : normalizedLang.startsWith('zh')
      ? 'zh'
      : normalizedLang.startsWith('de')
        ? 'de'
        : 'en';
  if (localizedMap) {
    if (localizedMap[langKey] && localizedMap[langKey].trim() !== '') {
      return localizedMap[langKey];
    }
    if (localizedMap.en && localizedMap.en.trim() !== '') {
      return localizedMap.en;
    }
  }
  return fallbackText ?? '';
}
