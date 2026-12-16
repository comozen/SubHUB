/**
 * 事件已经按开始时间升序排列时，用二分定位时间窗口的边界下标。
 * 只有 start 落在 [time - maxDuration, time] 的事件才可能正在显示，
 * 帧循环/进度回调只扫这个窗口，不再遍历全部事件。
 * @param {number[]} starts 升序排列的开始时间
 * @param {number} value
 * @returns {number} 第一个 start >= value 的下标
 */
export const windowStartIndex = (starts, value) => {
  let lo = 0;
  let hi = starts.length;
  while (lo < hi) {
    const mid = Math.floor((lo + hi) / 2);
    if (starts[mid] < value) {
      lo = mid + 1;
    } else {
      hi = mid;
    }
  }
  return lo;
};

/**
 * @param {number[]} starts 升序排列的开始时间
 * @param {number} value
 * @returns {number} 第一个 start > value 的下标
 */
export const windowEndIndex = (starts, value) => {
  let lo = 0;
  let hi = starts.length;
  while (lo < hi) {
    const mid = Math.floor((lo + hi) / 2);
    if (starts[mid] <= value) {
      lo = mid + 1;
    } else {
      hi = mid;
    }
  }
  return lo;
};
