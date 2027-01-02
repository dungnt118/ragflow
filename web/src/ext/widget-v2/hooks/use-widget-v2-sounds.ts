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

import { useCallback } from 'react';

function playSineTone(
  frequency: number,
  volume: number,
  durationSeconds: number,
): void {
  try {
    const AudioCtx =
      window.AudioContext ||
      (window as Window & { webkitAudioContext?: typeof AudioContext })
        .webkitAudioContext;
    if (!AudioCtx) {
      return;
    }
    const audioContext = new AudioCtx();
    const oscillator = audioContext.createOscillator();
    const gainNode = audioContext.createGain();
    oscillator.connect(gainNode);
    gainNode.connect(audioContext.destination);
    oscillator.frequency.value = frequency;
    oscillator.type = 'sine';
    gainNode.gain.setValueAtTime(volume, audioContext.currentTime);
    gainNode.gain.exponentialRampToValueAtTime(
      0.01,
      audioContext.currentTime + durationSeconds,
    );
    oscillator.start(audioContext.currentTime);
    oscillator.stop(audioContext.currentTime + durationSeconds);
  } catch {
    // Ignore AudioContext restrictions in headless or muted browsers.
  }
}

/**
 * Lightweight notification tone hook matching the v1 widget behavior.
 */
export function useWidgetV2Sounds(isMuted: boolean) {
  const playNotificationSound = useCallback(() => {
    if (!isMuted) {
      playSineTone(800, 0.25, 0.28);
    }
  }, [isMuted]);

  const playResponseSound = useCallback(() => {
    if (!isMuted) {
      playSineTone(600, 0.18, 0.2);
    }
  }, [isMuted]);

  return { playNotificationSound, playResponseSound };
}
