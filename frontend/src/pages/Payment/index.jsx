import React, { useState, useEffect } from 'react';
import { message, Spin } from 'antd';
import { useParams, useNavigate } from 'react-router-dom';
import api from '../../utils/api';
import './index.css';

const Payment = () => {
  const { order_number } = useParams();
  const navigate = useNavigate();
  const [orderInfo, setOrderInfo] = useState(null);
  const [loading, setLoading] = useState(false);

  // 获取订单详情
  useEffect(() => {
    const fetchOrderDetail = async () => {
      try {
        const response = await api.get(`/orders/detail/${order_number}`);
        const userInfoStr = localStorage.getItem('userInfo');
        if (userInfoStr) {
          try {
            const userInfo = JSON.parse(userInfoStr);
            if (userInfo.email !== response.data.user_email) {
              message.error('您没有权限查看此订单');
              return;
            }
          } catch (error) {
            console.error('解析用户信息失败:', error);
          }
        }
        setOrderInfo(response.data);
      } catch (err) {
        message.error('获取订单详情失败');
        console.log(err)
      }
    };
    if (!order_number || order_number === 'undefined' || order_number === '') {
      return;
    }
    fetchOrderDetail();
  }, [order_number]);

  // 模拟支付功能
  const handlePayment = async () => {
    setLoading(true);
    try {
      // 检查订单状态
      if (orderInfo.status !== 0) {
        message.error('订单已支付, 即将跳转到课程详情页！');
        navigate(`/course-detail/${orderInfo.course_id}`);
        return;
      }

      //TODO 这里可以添加实际的支付逻辑

      // 支付成功后, 写入支付状态
      const response = await api.post('/orders/pay', {
        order_number: order_number,
      });
      if (response.code !== 0) {
        message.error('支付状态写入失败');
        return;
      }

      message.success('支付成功, 即将跳转到课程详情页！');
      // 支付成功后可以跳转到订单页面或课程列表页面
      navigate(`/course-detail/${orderInfo.course_id}`);
    } catch (err) {
      message.error('支付失败');
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="payment-container">
      <Spin spinning={loading}>
        <div className="payment-content">
          <h1 className="font-bold text-2xl mb-4">订单支付</h1>
          {orderInfo ? (
            <>
              <div className="order-info">
                <p>订单号：{order_number}</p>
                <p>创建时间：{orderInfo.created_at.toLocaleString().replace('T', ' ').replace('Z', '')}</p>
                <p>用户名：{orderInfo.user_name}</p>
                <p>邮箱地址：{orderInfo.user_email}</p>
                <p className="font-bold">购买课程名称：{orderInfo.course_title}</p>
                <p className="font-bold">购买时长: {orderInfo.duration > 0 ? `${orderInfo.duration}个月` : '永久购买'}</p>
                <p className="font-bold">支付金额：¥{orderInfo.amount}</p>

                <p className="font-bold">状态：
                  {orderInfo.status === 0 ?
                    (<span className="text-red-500">未支付</span>) :
                    (<span className="text-green-500">已支付</span>)
                  }
                </p>
              </div>
              <div className="payment-actions">
                <button className="pay-button" onClick={handlePayment} disabled={orderInfo.status !== 0}>
                  {orderInfo.status === 0 ? '确认支付' : '已支付'}
                </button>
              </div>
              {orderInfo.status === 1 && (
                <a href={`/course-detail/${orderInfo.course_id}`} className="underline! underline-offset-2! ">
                  如未跳转, 请点击这里跳转课程详情页
                </a>
              )
              }
            </>
          ) : (
            <p>加载中...</p>
          )}
        </div>
      </Spin>
    </div>
  );
};

export default Payment;
