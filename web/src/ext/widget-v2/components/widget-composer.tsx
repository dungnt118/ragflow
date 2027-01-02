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

import { FileText, Loader2, Paperclip, Send, Square, X } from 'lucide-react';
import React, { useCallback, useRef } from 'react';
import type { AttachedUploadItem } from '../types';

export interface WidgetComposerProps {
  value: string;
  placeholder: string;
  accentColor: string;
  textColor: string;
  backgroundColor: string;
  footerText?: string;
  footerLink?: string;
  footerTextColor: string;
  disabled: boolean;
  sendLoading: boolean;
  allowUpload: boolean;
  isUploading: boolean;
  attachments: AttachedUploadItem[];
  onChange: (event: React.ChangeEvent<HTMLTextAreaElement>) => void;
  onKeyDown: (event: React.KeyboardEvent<HTMLTextAreaElement>) => void;
  onSend: () => void;
  onStop: () => void;
  onSelectFiles: (files: File[]) => void;
  onRemoveAttachment: (id: string) => void;
}

/**
 * Widget v2 composer with image/file attachment upload, paste support,
 * iOS-safe 16px mobile input font, dynamic Stop/Send button, and 44px touch targets.
 */
export const WidgetComposer: React.FC<WidgetComposerProps> = ({
  value,
  placeholder,
  accentColor,
  textColor,
  backgroundColor,
  footerText,
  footerLink,
  footerTextColor,
  disabled,
  sendLoading,
  allowUpload,
  isUploading,
  attachments,
  onChange,
  onKeyDown,
  onSend,
  onStop,
  onSelectFiles,
  onRemoveAttachment,
}) => {
  const fileInputRef = useRef<HTMLInputElement | null>(null);

  const handleTriggerFilePicker = useCallback(() => {
    fileInputRef.current?.click();
  }, []);

  const handleFileInputChange = useCallback(
    (event: React.ChangeEvent<HTMLInputElement>) => {
      const files = Array.from(event.target.files ?? []);
      if (files.length > 0) {
        onSelectFiles(files);
      }
      event.target.value = '';
    },
    [onSelectFiles],
  );

  const handlePaste = useCallback(
    (event: React.ClipboardEvent<HTMLTextAreaElement>) => {
      if (!allowUpload) {
        return;
      }
      const items = Array.from(event.clipboardData?.items ?? []);
      const imageFiles: File[] = [];
      for (const item of items) {
        if (item.kind === 'file' && item.type.startsWith('image/')) {
          const file = item.getAsFile();
          if (file) {
            imageFiles.push(file);
          }
        }
      }
      if (imageFiles.length > 0) {
        onSelectFiles(imageFiles);
      }
    },
    [allowUpload, onSelectFiles],
  );

  const canSend =
    !disabled && !sendLoading && !isUploading && value.trim().length > 0;

  return (
    <div
      className="shrink-0 border-t border-border-default px-2.5 pb-2.5 pt-2"
      style={{ backgroundColor }}
      data-testid="widget-v2-composer"
    >
      {attachments.length > 0 && (
        <div
          className="mb-2 flex gap-2 overflow-x-auto pb-1"
          data-testid="widget-v2-attachments"
        >
          {attachments.map((item) => (
            <div
              key={item.id}
              className="relative flex max-w-[180px] shrink-0 items-center gap-1.5 rounded-lg border border-border-default bg-bg-card px-2 py-1 text-xs"
            >
              {item.isImage && item.previewUrl ? (
                <img
                  src={item.previewUrl}
                  alt={item.name}
                  className="h-8 w-8 shrink-0 rounded object-cover"
                />
              ) : (
                <FileText className="size-4 shrink-0 text-text-secondary" />
              )}
              <div className="min-w-0 flex-1">
                <p
                  className="truncate text-xs font-medium text-text-primary"
                  title={item.name}
                >
                  {item.name}
                </p>
                {item.uploading ? (
                  <p className="text-[10px] text-text-secondary">
                    Đang tải {Math.round(item.progress)}%
                  </p>
                ) : item.error ? (
                  <p className="truncate text-[10px] text-state-error">
                    {item.error}
                  </p>
                ) : (
                  <p className="text-[10px] text-state-success">Sẵn sàng</p>
                )}
              </div>
              <button
                type="button"
                onClick={() => onRemoveAttachment(item.id)}
                aria-label={`Xóa tệp ${item.name}`}
                className="inline-flex h-7 w-7 shrink-0 items-center justify-center rounded-full text-text-secondary hover:bg-bg-base hover:text-text-primary"
              >
                <X className="size-3.5" />
              </button>
            </div>
          ))}
        </div>
      )}

      <div className="flex items-end gap-1.5">
        {allowUpload && (
          <>
            <input
              ref={fileInputRef}
              type="file"
              multiple
              accept="image/*,.pdf,.doc,.docx,.xls,.xlsx,.txt,.md,.csv"
              className="hidden"
              onChange={handleFileInputChange}
              data-testid="widget-v2-file-input"
            />
            <button
              type="button"
              onClick={handleTriggerFilePicker}
              disabled={disabled || isUploading}
              title="Đính kèm ảnh hoặc tệp"
              aria-label="Đính kèm ảnh hoặc tệp"
              className="inline-flex min-h-[44px] min-w-[44px] shrink-0 items-center justify-center rounded-full border border-border-button text-text-secondary transition-colors hover:bg-bg-card hover:text-text-primary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-border-accent disabled:cursor-not-allowed disabled:opacity-50"
              data-testid="widget-v2-upload-btn"
            >
              {isUploading ? (
                <Loader2 className="size-4 animate-spin" />
              ) : (
                <Paperclip className="size-4" />
              )}
            </button>
          </>
        )}

        <div className="min-w-0 flex-1">
          <textarea
            value={value}
            onChange={onChange}
            onKeyDown={onKeyDown}
            onPaste={handlePaste}
            placeholder={placeholder}
            rows={1}
            disabled={disabled}
            className="block max-h-[120px] min-h-[44px] w-full resize-none rounded-2xl border border-border-button px-3.5 py-2.5 text-[16px] leading-snug focus:border-border-accent focus:outline-none focus:ring-2 focus:ring-border-accent/30 disabled:cursor-not-allowed disabled:opacity-60 sm:text-sm"
            style={{
              color: textColor,
              backgroundColor,
            }}
            data-testid="widget-v2-input"
          />
        </div>

        {sendLoading ? (
          <button
            type="button"
            onClick={onStop}
            title="Dừng sinh câu trả lời"
            aria-label="Dừng sinh câu trả lời"
            className="inline-flex min-h-[44px] min-w-[44px] shrink-0 items-center justify-center rounded-full bg-state-error text-white transition-opacity hover:opacity-90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-state-error"
            data-testid="widget-v2-stop-btn"
          >
            <Square className="size-4 fill-current" />
          </button>
        ) : (
          <button
            type="button"
            onClick={onSend}
            disabled={!canSend}
            title="Gửi tin nhắn"
            aria-label="Gửi tin nhắn"
            className="inline-flex min-h-[44px] min-w-[44px] shrink-0 items-center justify-center rounded-full text-white transition-opacity hover:opacity-90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-border-accent disabled:cursor-not-allowed disabled:opacity-45"
            style={{ backgroundColor: accentColor }}
            data-testid="widget-v2-send-btn"
          >
            <Send className="size-4" />
          </button>
        )}
      </div>

      {footerText && (
        <div
          className="-mx-2.5 -mb-2.5 mt-2 px-3 py-2 text-center text-xs"
          style={{
            backgroundColor: accentColor,
            color: footerTextColor,
          }}
        >
          {footerLink ? (
            <a
              href={footerLink}
              target="_blank"
              rel="noopener noreferrer"
              className="underline underline-offset-2 hover:opacity-90"
              style={{ color: footerTextColor }}
            >
              {footerText}
            </a>
          ) : (
            footerText
          )}
        </div>
      )}
    </div>
  );
};
