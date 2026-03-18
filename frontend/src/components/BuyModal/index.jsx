import { useEffect, useState } from "react";
import { useNavigate } from 'react-router-dom';
import { Modal, Form, Radio, Avatar, Divider } from 'antd';
import { UserOutlined } from '@ant-design/icons';
import React from 'react';
import api from '../../utils/api';
import './index.css';

const BuyModal = ({ course, show, onClose }) => {
  const navigate = useNavigate();
  const [user, setUser] = useState({});
  const [form] = Form.useForm();
  const [amount, setAmount] = useState(0);
  const [orderNumber, setOrderNumber] = useState(null);

  if (!course) {
    console.error('课程信息缺失, 购买失败');
    return null;
  }

  useEffect(() => {
    const userInfoStr = localStorage.getItem('userInfo');
    if (userInfoStr) {
      try {
        const userInfo = JSON.parse(userInfoStr);
        setUser({
          userID: userInfo.userID || '',
          email: userInfo.email || '',
        });
      } catch (error) {
        console.error('解析用户信息失败:', error);
      }
    }
  }, []);

  const handleGoToPay = async () => {
    try {
      if (!orderNumber) {
        // 验证表单
        const values = await form.validateFields();
        const paymentMethod = values.payment_method;
        const duration = {
          monthly: 1,
          yearly: 12,
          lifetime: -1,
        };

        // 发送创建订单请求
        const response = await api.post('/orders', {
          course_id: parseInt(course.id),
          duration: duration[paymentMethod] || 0,
          amount: amount,
        });

        // 保存订单信息
        setOrderNumber(response.data.order_number);
      }
    } catch (err) {
      console.log('创建订单失败:', err);
    } finally {
      setAmount(0);
      form.resetFields();
    }
  };

  useEffect(() => {
    if (orderNumber) {
      // 跳转到支付页面
      navigate(`/payment/${orderNumber}`);
    }
  }, [orderNumber]);

  // 当模态框打开时，设置默认的价格
  useEffect(() => {
    if (show && course && course.payment_methods.length > 0) {
      const defaultMethod = course.payment_methods[0];
      form.setFieldsValue({ payment_method: defaultMethod });

      // 设置默认价格
      switch (defaultMethod) {
        case 'monthly':
          setAmount(course.price_monthly);
          break;
        case 'yearly':
          setAmount(course.price_yearly);
          break;
        case 'lifetime':
          setAmount(course.price_lifetime);
          break;
        default:
          setAmount(0);
          break;
      }
    }
  }, [show, course]);

  const getPrice = () => {
    const paymentMethod = form.getFieldValue('payment_method');
    switch (paymentMethod) {
      case 'monthly':
        setAmount(course.price_monthly);
        break;
      case 'yearly':
        setAmount(course.price_yearly);
        break;
      case 'lifetime':
        setAmount(course.price_lifetime);
        break;
      default:
        setAmount(0);
        break;
    }
  };

  return (
    <Modal
      title={
        <div className="flex items-center cursor-pointer">
          <Avatar
            icon={<UserOutlined />}
            style={{ marginRight: '8px', backgroundColor: '#87d068' }}
          />
          <span>{user.email}</span>
        </div>
      }
      open={show}
      onCancel={() => {
        setAmount(0);
        form.resetFields();
        onClose();
      }}
      onOk={() => {
        handleGoToPay();
      }}
      okText="前往支付"
      cancelText="取消"
      destroyOnHidden
      centered
    >
      <Divider />
      <div className="flex items-center mx-3 my-4">
        <span className="text-left">
          当前购买课程：
        </span>
        <span className="text-left font-bold">
          {course.title}
        </span>
      </div>
      <Form form={form}>
        <Form.Item label="选择支付方式" name="payment_method" rules={[{ required: true, message: '请选择支付方式' }]} initialValue={course.payment_methods[0]}>
          <Radio.Group onChange={getPrice}>
            <div className="payment-options">
              {course.payment_methods.includes('monthly') && (
                <Radio.Button value="monthly" className="payment-option">
                  <div className="payment-type">包月</div>
                  <div className="payment-price">¥{course.price_monthly}</div>
                </Radio.Button>
              )}
              {course.payment_methods.includes('yearly') && (
                <Radio.Button value="yearly" className="payment-option">
                  <div className="payment-type">包年</div>
                  <div className="payment-price">¥{course.price_yearly}</div>
                </Radio.Button>
              )}
              {course.payment_methods.includes('lifetime') && (
                <Radio.Button value="lifetime" className="payment-option">
                  <div className="payment-type">永久</div>
                  <div className="payment-price">¥{course.price_lifetime}</div>
                </Radio.Button>
              )}
            </div>
          </Radio.Group>
        </Form.Item>
      </Form>
      <div className="total-price">
        总价：¥{amount}
      </div>
    </Modal >
  );
}

export default BuyModal;
