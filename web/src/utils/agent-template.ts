import { LanguageAbbreviation } from '@/constants/common';
import { IFlowTemplate } from '@/interfaces/database/agent';

type LocalizedTemplateText = IFlowTemplate['title'];

function normalizeLocalizedText(
  text: LocalizedTemplateText | null | undefined,
  fallback: string,
): LocalizedTemplateText {
  const en = text?.en ?? fallback;
  return {
    en,
    zh: text?.zh ?? en,
    de: text?.de ?? en,
    ...(text?.vi ? { vi: text.vi } : {}),
  };
}

export function resolveTemplateLanguage(
  language: string,
): keyof IFlowTemplate['title'] {
  const lower = (language || '').toLowerCase();
  if (language === LanguageAbbreviation.Zh || lower.startsWith('zh')) {
    return 'zh';
  }
  if (language === LanguageAbbreviation.De || lower.startsWith('de')) {
    return 'de';
  }
  if (language === LanguageAbbreviation.Vi || lower.startsWith('vi')) {
    return 'vi';
  }
  return 'en';
}

export function normalizeAgentTemplates(
  templates: IFlowTemplate[] | null | undefined,
): IFlowTemplate[] {
  return (templates ?? [])
    .filter((template) => template.id?.trim())
    .map((template) => ({
      ...template,
      title: normalizeLocalizedText(template.title, template.id),
      description: normalizeLocalizedText(template.description, ''),
    }));
}
