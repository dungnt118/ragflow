/*
 *  Copyright 2026 The InfiniFlow Authors. All Rights Reserved.
 *
 *  Licensed under the Apache License, Version 2.0 (the "License");
 *  you may not use this file except in compliance with the License.
 *  You may obtain a copy of the License at
 *
 *      http://www.apache.org/licenses/LICENSE-2.0
 *
 *  Unless required by applicable law or agreed to in writing, software
 *  distributed under the License is distributed on an "AS IS" BASIS,
 *  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 *  See the License for the specific language governing permissions and
 *  limitations under the License.
 */

import Image, { AuthenticatedImg } from '@/components/image';
import { LoadingDots } from '@/components/loading-dots';
import SvgIcon from '@/components/svg-icon';
import { useIsDarkTheme } from '@/components/theme-provider';
import { Button } from '@/components/ui/button';
import {
  HoverCard,
  HoverCardContent,
  HoverCardTrigger,
} from '@/components/ui/hover-card';
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from '@/components/ui/tooltip';
import { RehypeSanitizeAssistantMarkdown } from '@/constants/markdown-rehype-plugins';
import { MarkdownRemarkPlugins } from '@/constants/markdown-remark-plugins';
import {
  useFetchDocumentThumbnailsByIds,
  useGetDocumentUrl,
} from '@/hooks/use-document-request';
import { useLoadingPause } from '@/hooks/use-loading-pause';
import type { IReference, IReferenceChunk } from '@/interfaces/database/chat';
import { cn } from '@/lib/utils';
import {
  parseCitationIndex,
  preprocessLaTeX,
  replaceRetrievingToSection,
  replaceTextByOldReg,
  replaceThinkToSection,
  resolveCitationChunk,
  showImage,
} from '@/utils/chat';
import {
  type CitationKey,
  citationMarkerReg,
  citationWholeMarkerReg,
} from '@/utils/citation-utils';
import { getExtension } from '@/utils/document-util';
import { supportsSourceLocate } from '@/utils/source-locate';
import { getDirAttribute } from '@/utils/text-direction';
import { InfoCircleOutlined } from '@ant-design/icons';
import * as HoverCardPrimitive from '@radix-ui/react-hover-card';
import DOMPurify from 'dompurify';
import 'katex/dist/katex.min.css';
import { omit } from 'lodash';
import pipe from 'lodash/fp/pipe';
import React, { useCallback, useEffect, useMemo, useState } from 'react';
import { useTranslation } from 'react-i18next';
import Markdown from 'react-markdown';
import reactStringReplace from 'react-string-replace';
import SyntaxHighlighter from 'react-syntax-highlighter';
import {
  oneDark,
  oneLight,
} from 'react-syntax-highlighter/dist/esm/styles/prism';
import rehypeKatex from 'rehype-katex';
import rehypeRaw from 'rehype-raw';
import { visitParents } from 'unist-util-visit-parents';
import type { DraftConfirmState, GalleryImageItem } from '../types';
import { extractDraftCardsFromMarkdown } from '../utils/draft-parser';
import {
  classifyVideoUrl,
  extractMarkdownImages,
  extractVideoCardsFromMarkdown,
  isAtlasPublicMediaUrl,
  isSafeHttpUrl,
  isSafeImageSrc,
} from '../utils/media-classifier';
import styles from '../widget-v2.module.less';
import { AtlasImageCarousel, AtlasImageLightbox } from './atlas-image-gallery';
import { AtlasVideoCard } from './atlas-video-card';
import { DraftConfirmCard } from './draft-confirm-card';
import { MermaidDiagram } from './mermaid-diagram';

export interface WidgetV2MarkdownProps {
  content: string;
  loading: boolean;
  reference: IReference;
  isDarkTheme?: boolean;
  clickDocumentButton?: (documentId: string, chunk: IReferenceChunk) => void;
  draftStates: Record<string, DraftConfirmState>;
  onConfirmDraft: (draftId: string, regcode?: string) => void;
}

const getChunkKey = (match: string) => parseCitationIndex(match);

const rehypeWrapReference = () => (tree: any) => {
  visitParents(tree, 'text', (node, ancestors) => {
    const latestAncestor = ancestors[ancestors.length - 1];
    if (
      latestAncestor &&
      latestAncestor.tagName !== 'custom-typography' &&
      latestAncestor.tagName !== 'code'
    ) {
      node.type = 'element';
      node.tagName = 'custom-typography';
      node.properties = {};
      node.children = [{ type: 'text', value: node.value }];
    }
  });
};

/**
 * Rich Widget v2 assistant Markdown renderer supporting Mermaid diagrams,
 * Atlas image carousels & Lightbox zoom, Range-206 video cards, QLTN 1-tap
 * draft confirmation cards, scrollable tables, and RAGFlow citations.
 */
export const WidgetV2Markdown: React.FC<WidgetV2MarkdownProps> = ({
  content,
  loading,
  reference,
  isDarkTheme: isDarkThemeProp,
  clickDocumentButton,
  draftStates,
  onConfirmDraft,
}) => {
  const { t } = useTranslation();
  const { setDocumentIds, data: fileThumbnails } =
    useFetchDocumentThumbnailsByIds();
  const getDocumentUrl = useGetDocumentUrl();
  const appIsDarkTheme = useIsDarkTheme();
  const isDarkTheme = isDarkThemeProp ?? false;
  void appIsDarkTheme;

  const [lightboxOpen, setLightboxOpen] = useState(false);
  const [lightboxIndex, setLightboxIndex] = useState(0);

  const { drafts, cleanedMarkdown } = useMemo(
    () => extractDraftCardsFromMarkdown(content),
    [content],
  );

  const markdownImages = useMemo(
    () => extractMarkdownImages(cleanedMarkdown),
    [cleanedMarkdown],
  );

  const videoCards = useMemo(
    () => extractVideoCardsFromMarkdown(cleanedMarkdown),
    [cleanedMarkdown],
  );

  const videoSrcSet = useMemo(
    () => new Set(videoCards.map((item) => item.src)),
    [videoCards],
  );

  const processedContent = useMemo(() => {
    const nextText = replaceTextByOldReg(cleanedMarkdown || '');
    const thinkSummary = loading
      ? `${t('chat.thinking', 'Đang suy nghĩ')}...`
      : t('chat.thought', 'Quá trình suy luận');
    return pipe(
      (value: string) => replaceThinkToSection(value, thinkSummary),
      replaceRetrievingToSection,
      preprocessLaTeX,
    )(nextText);
  }, [cleanedMarkdown, loading, t]);

  useEffect(() => {
    const docAggs = reference?.doc_aggs;
    const docList = Array.isArray(docAggs)
      ? docAggs
      : Object.values(docAggs ?? {});
    setDocumentIds(docList.map((item: any) => item.doc_id).filter(Boolean));
  }, [reference, setDocumentIds]);

  const chunkImages = useMemo<GalleryImageItem[]>(() => {
    const items: GalleryImageItem[] = [];
    const seen = new Set<string>();
    const chunks = reference?.chunks ?? [];
    for (const chunk of chunks) {
      if (showImage(chunk?.doc_type) && chunk.image_id) {
        const key = `${chunk.document_id ?? ''}:${chunk.image_id}`;
        if (!seen.has(key)) {
          seen.add(key);
          items.push({
            src: '',
            alt: chunk.document_name || 'Ảnh trích dẫn',
            isAtlas: false,
            isInternalChunk: true,
            imageId: chunk.image_id,
            documentId: chunk.document_id,
          });
        }
      }
    }
    return items;
  }, [reference?.chunks]);

  const allLightboxImages = useMemo(
    () => [...markdownImages, ...chunkImages],
    [chunkImages, markdownImages],
  );

  const openLightboxAt = useCallback((index: number) => {
    setLightboxIndex(Math.max(0, index));
    setLightboxOpen(true);
  }, []);

  const handleCloseLightbox = useCallback(() => {
    setLightboxOpen(false);
  }, []);

  const handleDocumentButtonClick = useCallback(
    (
      documentId: string,
      chunk: IReferenceChunk,
      fileExtension: string,
      documentUrl?: string,
    ) =>
      () => {
        if (!documentId) return;
        if (supportsSourceLocate(fileExtension) && clickDocumentButton) {
          clickDocumentButton(documentId, chunk);
          return;
        }
        if (!documentUrl) return;
        if (/^https?:\/\//i.test(documentUrl)) {
          window.open(documentUrl, '_blank', 'noopener,noreferrer');
          return;
        }
        window.open(
          `/document/${documentId}?ext=${fileExtension}&resource=document`,
          '_blank',
          'noopener,noreferrer',
        );
      },
    [clickDocumentButton],
  );

  const getReferenceInfo = useCallback(
    (chunkKey: CitationKey) => {
      const chunkItem = resolveCitationChunk(reference?.chunks, chunkKey);
      if (!chunkItem) return null;
      const docAggsArray = Array.isArray(reference?.doc_aggs)
        ? reference.doc_aggs
        : Object.values(reference?.doc_aggs ?? {});
      const document = docAggsArray.find(
        (item: any) => item?.doc_id === chunkItem?.document_id,
      ) as any;
      const documentId = document?.doc_id;
      const documentUrl =
        document?.url ?? (documentId ? getDocumentUrl(documentId) : undefined);
      const fileThumbnail = documentId ? fileThumbnails[documentId] : '';
      const fileExtension = documentId
        ? getExtension(document?.doc_name ?? '')
        : '';
      return {
        documentUrl,
        fileThumbnail,
        fileExtension,
        imageId: chunkItem.image_id,
        chunkItem,
        documentId,
        document,
      };
    },
    [fileThumbnails, getDocumentUrl, reference],
  );

  const renderPopoverContent = useCallback(
    (chunkKey: CitationKey) => {
      const info = getReferenceInfo(chunkKey);
      if (!info) {
        return (
          <div className="p-2 text-xs text-state-error">
            Thiếu thông tin tài liệu trích dẫn.
          </div>
        );
      }
      const {
        documentUrl,
        fileThumbnail,
        fileExtension,
        imageId,
        chunkItem,
        documentId,
        document,
      } = info;

      return (
        <div
          key={`popover-content-${chunkItem.id}`}
          className={cn('flex gap-2', styles.citationContent)}
        >
          {imageId && (
            <Image
              id={imageId}
              documentId={documentId}
              className="m-1 h-20 w-20 cursor-pointer rounded object-contain"
              onClick={() => {
                const idx = allLightboxImages.findIndex(
                  (item) =>
                    item.isInternalChunk &&
                    item.imageId === imageId &&
                    item.documentId === documentId,
                );
                if (idx >= 0) {
                  openLightboxAt(idx);
                }
              }}
            />
          )}
          <div className="min-w-0 flex-1 space-y-2">
            <div
              dangerouslySetInnerHTML={{
                __html: DOMPurify.sanitize(chunkItem?.content ?? ''),
              }}
              className="prose-sm max-h-[220px] overflow-y-auto rounded bg-bg-base p-2 text-xs leading-relaxed text-text-primary"
            />
            {documentId && (
              <div className="flex items-center gap-1.5">
                {fileThumbnail ? (
                  <AuthenticatedImg
                    src={fileThumbnail}
                    alt={document?.doc_name}
                    className="h-5 w-5 shrink-0 rounded"
                  />
                ) : (
                  <SvgIcon name={`file-icon/${fileExtension}`} width={18} />
                )}
                <Tooltip>
                  <TooltipTrigger asChild>
                    <Button
                      size="sm"
                      variant="link"
                      className="h-auto min-w-0 flex-1 justify-start p-0 text-left text-xs"
                      onClick={handleDocumentButtonClick(
                        documentId,
                        chunkItem,
                        fileExtension,
                        documentUrl,
                      )}
                      disabled={
                        !documentUrl && !supportsSourceLocate(fileExtension)
                      }
                    >
                      <span className="truncate">
                        {document?.doc_name ?? 'Tài liệu không tên'}
                      </span>
                    </Button>
                  </TooltipTrigger>
                  <TooltipContent>
                    {document?.doc_name ?? 'Tài liệu không tên'}
                  </TooltipContent>
                </Tooltip>
              </div>
            )}
          </div>
        </div>
      );
    },
    [
      allLightboxImages,
      getReferenceInfo,
      handleDocumentButtonClick,
      openLightboxAt,
    ],
  );

  const renderReference = useCallback(
    (text: string) => {
      return reactStringReplace(text, citationWholeMarkerReg, (match, i) => {
        const chunkKey = getChunkKey(match);
        const info = getReferenceInfo(chunkKey);

        if (!info) {
          return (
            <Tooltip key={`err-tooltip-${i}`}>
              <TooltipTrigger asChild>
                <InfoCircleOutlined className={styles.referenceIcon} />
              </TooltipTrigger>
              <TooltipContent>
                {loading ? t('chat.searching') : 'Chưa có trích dẫn'}
              </TooltipContent>
            </Tooltip>
          );
        }

        const { imageId, chunkItem, documentId } = info;
        if (showImage(chunkItem?.doc_type) && imageId) {
          const lightboxIdx = allLightboxImages.findIndex(
            (item) =>
              item.isInternalChunk &&
              item.imageId === imageId &&
              item.documentId === documentId,
          );
          return (
            <Image
              key={`img-${i}`}
              id={imageId}
              documentId={documentId}
              className="my-2 block max-h-48 max-w-full cursor-zoom-in rounded object-contain"
              onClick={() => openLightboxAt(lightboxIdx >= 0 ? lightboxIdx : 0)}
            />
          );
        }

        return (
          <HoverCard key={`hovercard-${i}`}>
            <HoverCardTrigger asChild>
              <InfoCircleOutlined className={styles.referenceIcon} />
            </HoverCardTrigger>
            <HoverCardPrimitive.Portal>
              <HoverCardContent
                collisionPadding={8}
                className="max-h-[var(--radix-hover-card-content-available-height)] w-[min(320px,calc(100vw-24px))]"
              >
                {renderPopoverContent(chunkKey)}
              </HoverCardContent>
            </HoverCardPrimitive.Portal>
          </HoverCard>
        );
      });
    },
    [
      allLightboxImages,
      getReferenceInfo,
      loading,
      openLightboxAt,
      renderPopoverContent,
      t,
    ],
  );

  const hasMultiImageCarousel = markdownImages.length >= 2;
  const dir = getDirAttribute(content.replace(citationMarkerReg, ''));
  const showLoadingDots = useLoadingPause(loading, content);

  const markdownComponents = useMemo(
    () =>
      ({
        p: (props: any) => {
          const { children, node, ...rest } = props;
          void node;
          return <p {...rest}>{children}</p>;
        },
        'custom-typography': ({ children }: { children: string }) =>
          renderReference(children),
        table: (props: any) => {
          const { children, node, ...rest } = props;
          void node;
          return (
            <div className="my-2 w-full max-w-full overflow-x-auto rounded-lg border border-border-default">
              <table {...rest}>{children}</table>
            </div>
          );
        },
        a: (props: any) => {
          const { href, children, node, ...rest } = props;
          void node;
          const rawHref = typeof href === 'string' ? href.trim() : '';
          if (!rawHref || !isSafeHttpUrl(rawHref)) {
            return <span>{children}</span>;
          }
          if (videoSrcSet.has(rawHref) || classifyVideoUrl(rawHref).isVideo) {
            return null;
          }
          return (
            <a
              {...rest}
              href={rawHref}
              target="_blank"
              rel="noopener noreferrer"
              className="break-words underline underline-offset-2"
              style={{ color: 'var(--wv2-accent, #2563eb)' }}
            >
              {children}
            </a>
          );
        },
        img: (props: any) => {
          const { src, alt, node } = props;
          void node;
          const rawSrc = typeof src === 'string' ? src.trim() : '';
          if (!rawSrc || !isSafeImageSrc(rawSrc)) {
            return null;
          }
          // Multi-image messages display a dedicated swipeable carousel below.
          if (hasMultiImageCarousel) {
            return null;
          }
          const idx = markdownImages.findIndex((item) => item.src === rawSrc);
          const safeAlt =
            typeof alt === 'string' && alt.trim()
              ? alt.trim()
              : 'Hình ảnh hướng dẫn';
          const isAtlas = isAtlasPublicMediaUrl(rawSrc);
          return (
            <button
              type="button"
              onClick={() => openLightboxAt(idx >= 0 ? idx : 0)}
              aria-label={`Phóng to ảnh: ${safeAlt}`}
              className="my-2 block w-full max-w-full cursor-zoom-in overflow-hidden rounded-xl border border-border-default bg-bg-card p-0 text-left focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-border-accent"
              data-testid="atlas-image-trigger-0"
            >
              <img
                src={rawSrc}
                alt={safeAlt}
                loading="lazy"
                className="mx-auto block max-h-[220px] w-full bg-bg-base object-contain"
              />
              <span className="flex items-center justify-between gap-2 border-t border-border-default px-2.5 py-1.5 text-xs text-text-secondary">
                <span className="truncate font-medium text-text-primary">
                  {safeAlt}
                </span>
                {isAtlas && (
                  <span className="shrink-0 text-[11px]">EvidenceAtlas</span>
                )}
              </span>
            </button>
          );
        },
        code(props: any) {
          const { children, className, node, ...rest } = props;
          void node;
          const match = /language-([\w-]+)/.exec(className || '');
          const lang = match?.[1]?.toLowerCase() ?? '';
          const rawCode = String(children).replace(/\n$/, '');

          if (lang === 'mermaid') {
            return (
              <MermaidDiagram
                source={rawCode}
                isStreaming={loading}
                isDarkTheme={isDarkTheme}
              />
            );
          }

          if (match) {
            return (
              <div className="my-2 w-full max-w-full overflow-x-auto rounded-lg">
                <SyntaxHighlighter
                  {...omit(rest, 'inline')}
                  PreTag="div"
                  language={lang}
                  style={isDarkTheme ? oneDark : oneLight}
                  wrapLongLines
                >
                  {rawCode}
                </SyntaxHighlighter>
              </div>
            );
          }

          return (
            <code
              {...rest}
              className={cn(
                className,
                'break-words rounded bg-bg-card px-1 py-0.5 text-xs text-text-primary',
              )}
            >
              {children}
            </code>
          );
        },
      }) as any,
    [
      hasMultiImageCarousel,
      isDarkTheme,
      loading,
      markdownImages,
      openLightboxAt,
      renderReference,
      videoSrcSet,
    ],
  );

  if (loading && content === '') {
    return (
      <div className={styles.markdownBody} dir={dir}>
        <LoadingDots
          className="py-0.5 text-text-secondary"
          label={t('chat.typingIndicator', 'Đang soạn câu trả lời...')}
        />
      </div>
    );
  }

  return (
    <div className={styles.markdownBody} dir={dir}>
      {processedContent && (
        <Markdown
          rehypePlugins={[
            rehypeRaw,
            RehypeSanitizeAssistantMarkdown,
            rehypeWrapReference,
            rehypeKatex,
          ]}
          remarkPlugins={MarkdownRemarkPlugins}
          className="prose-sm max-w-full space-y-2 text-sm leading-relaxed"
          components={markdownComponents}
        >
          {processedContent}
        </Markdown>
      )}

      {hasMultiImageCarousel && (
        <AtlasImageCarousel
          images={markdownImages}
          onOpenLightbox={openLightboxAt}
        />
      )}

      {videoCards.map((video) => (
        <AtlasVideoCard key={video.src} video={video} />
      ))}

      {drafts.map((draft) => (
        <DraftConfirmCard
          key={draft.draftId}
          draft={draft}
          confirmState={draftStates[draft.draftId]}
          onConfirm={onConfirmDraft}
        />
      ))}

      {showLoadingDots && (
        <LoadingDots className="ml-1 inline-block text-text-secondary" />
      )}

      <AtlasImageLightbox
        images={allLightboxImages}
        initialIndex={lightboxIndex}
        open={lightboxOpen}
        onClose={handleCloseLightbox}
      />
    </div>
  );
};
