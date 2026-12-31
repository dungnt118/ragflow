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

import { Modal } from '@/components/ui/modal/modal';
import { formatFileSize } from '@/utils/common-util';
import { TFunction } from 'i18next';

export const FolderDownloadWarningSizeBytes = 15 * 1024 * 1024;

export function normalizeArchiveFilename(name?: string, isFolder = true) {
  let cleaned = (name ?? '').trim().replace(/^\.+/, '');
  if (!isFolder && cleaned.includes('.')) {
    cleaned = cleaned.replace(/\.[^/.]+$/, '');
  }
  const baseName = cleaned || 'files';
  return baseName.toLowerCase().endsWith('.zip') ? baseName : `${baseName}.zip`;
}

export function confirmLargeDownloadIfNeeded(
  sizeBytes: number,
  t: TFunction,
  onConfirm: () => void,
) {
  if (sizeBytes > FolderDownloadWarningSizeBytes) {
    Modal.confirm({
      title: t('fileManager.largeDownloadWarningTitle'),
      content: t('fileManager.largeDownloadWarningContent', {
        size: formatFileSize(sizeBytes),
      }),
      okText: t('common.ok'),
      cancelText: t('common.cancel'),
      onOk: onConfirm,
    });
    return;
  }
  onConfirm();
}
