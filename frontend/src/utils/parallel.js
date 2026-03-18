/**
 * 并发控制函数 - 限制最大并发数
 * @param {Array} tasks - 任务列表
 * @param {number} limit - 最大并发数
 * @param {Function} taskFn - 任务执行函数
 * @returns {Promise} - 返回所有任务完成的Promise
 */
export const parallelLimit = async (tasks, limit, taskFn) => {
  const results = [];
  const executing = [];

  for (const task of tasks) {
    // 创建一个执行任务的Promise
    const promise = Promise.resolve().then(() => taskFn(task));
    results.push(promise);

    // 限制并发数量
    const executionPromise = promise.then(() => {
      executing.splice(executing.indexOf(executionPromise), 1);
    });
    executing.push(executionPromise);

    // 如果达到并发限制，等待任一任务完成
    if (executing.length >= limit) {
      await Promise.race(executing);
    }
  }

  // 等待所有任务完成
  return Promise.all(results);
};

export default parallelLimit;